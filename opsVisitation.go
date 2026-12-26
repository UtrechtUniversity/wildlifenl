package wildlifenl

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
	"github.com/UtrechtUniversity/wildlifenl/stores"
	"github.com/danielgtaylor/huma/v2"
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
	"github.com/paulmach/orb/project"
)

type VisitationHolder struct {
	Body *models.Visitation `json:"visitation"`
}

type VisitationInput struct {
	Start       time.Time `query:"start" format:"date-time" required:"true" doc:"The start moment of the time span."`
	End         time.Time `query:"end" format:"date-time" required:"true" doc:"The end moment of the time span."`
	LivingLabID string    `query:"livingLabID" format:"uuid" required:"true" doc:"The ID of the living lab."`
	CellSize    float64   `query:"cellSize" minimum:"20" maximum:"10000" required:"true" doc:"The size of the heatmap cells in meters."`
}

type visitationOperations Operations

// visitationGrid is the heatmap grid of a living lab in Mercator coordinates.
type visitationGrid struct {
	minX, minY float64
	cellSize   float64
	nx, ny     int
}

func newVisitationGrid(b orb.Bound, cellSize float64) visitationGrid {
	return visitationGrid{
		minX:     b.Min[0],
		minY:     b.Min[1],
		cellSize: cellSize,
		nx:       int(math.Ceil((b.Max[0] - b.Min[0]) / cellSize)),
		ny:       int(math.Ceil((b.Max[1] - b.Min[1]) / cellSize)),
	}
}

// locate returns the indices of the cell that contains a WGS84 point, or false if the point is outside the grid.
func (g visitationGrid) locate(p orb.Point) (int, int, bool) {
	mercatorPoint := project.Point(p, project.WGS84.ToMercator)
	ix := int(math.Floor((mercatorPoint[0] - g.minX) / g.cellSize))
	iy := int(math.Floor((mercatorPoint[1] - g.minY) / g.cellSize))
	return ix, iy, ix >= 0 && iy >= 0 && ix < g.nx && iy < g.ny
}

// bound returns a WGS84 bound that contains every point locate accepts. It covers the whole grid rather than the
// living lab, because the last column and row can extend past the polygon and points there are counted too.
func (g visitationGrid) bound() orb.Bound {
	const margin = 1.0 // In projected meters, far more than the rounding errors of projecting back and forth. locate decides on the extra points.
	b := project.Bound(orb.Bound{
		Min: orb.Point{g.minX - margin, g.minY - margin},
		Max: orb.Point{g.minX + float64(g.nx)*g.cellSize + margin, g.minY + float64(g.ny)*g.cellSize + margin},
	}, project.Mercator.ToWGS84)
	// ToMercator puts all latitudes beyond about 85.05 degrees on the same line, so a grid that reaches it counts points up to the pole.
	if b.Min[1] < -85 {
		b.Min[1] = -90
	}
	if b.Max[1] > 85 {
		b.Max[1] = 90
	}
	return b
}

func newVisitationOperations() *visitationOperations {
	return &visitationOperations{Endpoint: "visitation"}
}

func (o *visitationOperations) RegisterGetForLivingLab(api huma.API) {
	name := "Get Visitation For Living Lab"
	description := "Retrieve visitation within a time span for a certain living lab."
	path := "/" + o.Endpoint + "/"
	scopes := []string{"nature-area-manager", "wildlife-manager", "herd-manager"}
	method := http.MethodGet
	huma.Register(api, huma.Operation{
		OperationID: name, Summary: name, Path: path, Method: method, Tags: []string{o.Endpoint}, Description: generateDescription(description, scopes), Security: []map[string][]string{{"auth": scopes}},
	}, func(ctx context.Context, input *VisitationInput) (*VisitationHolder, error) {
		if !input.Start.Before(input.End) {
			return nil, huma.Error400BadRequest("'start' must be before 'end'")
		}
		livingLab, err := stores.NewLivingLabStore(relationalDB).Get(input.LivingLabID)
		if err != nil {
			return nil, handleError(err)
		}
		livingLabPoints := make([]orb.Point, 0)
		for _, p := range livingLab.Definition {
			livingLabPoints = append(livingLabPoints, orb.Point{p.Longitude, p.Latitude})
		}
		livingLabPoints = append(livingLabPoints, orb.Point{livingLab.Definition[0].Longitude, livingLab.Definition[0].Latitude})

		mercatorPolygon := project.Polygon(orb.Polygon{livingLabPoints}, project.WGS84.ToMercator)
		grid := newVisitationGrid(mercatorPolygon.Bound(), input.CellSize)

		trackingReadings, err := stores.NewTrackingReadingStore(relationalDB, timeseriesDB).GetForTimespanWithin(input.Start, input.End, grid.bound())
		if err != nil {
			return nil, handleError(err)
		}
		humanPoints := make([]orb.Point, 0)
		for _, r := range trackingReadings {
			humanPoints = append(humanPoints, orb.Point{r.Location.Longitude, r.Location.Latitude})
		}

		type cell struct {
			centroidX float64
			centroidY float64
			count     int
		}
		cells := make(map[int]cell)
		key := func(x, y int) int { return x*1000000 + y }

		for ix := range grid.nx {
			centroidX := grid.minX + (float64(ix)+0.5)*input.CellSize
			for iy := range grid.ny {
				centroidY := grid.minY + (float64(iy)+0.5)*input.CellSize
				if planar.RingContains(mercatorPolygon[0], orb.Point{centroidX, centroidY}) { // Keep cells whose centroid is inside the polygon.
					cells[key(ix, iy)] = cell{centroidX: centroidX, centroidY: centroidY, count: 0}
				}
			}
		}

		for _, p := range humanPoints { // Aggregate human points into cells.
			ix, iy, ok := grid.locate(p)
			if !ok {
				continue
			}
			k := key(ix, iy)
			if gc, ok := cells[k]; ok {
				gc.count++
				cells[k] = gc
			}
		}

		visitation := models.Visitation{
			LivingLab: livingLab,
			Cells:     make([]models.VisitationCell, 0),
		}
		for _, c := range cells {
			centroidWGS := project.Point(orb.Point{c.centroidX, c.centroidY}, project.Mercator.ToWGS84)
			visitation.Cells = append(visitation.Cells, models.VisitationCell{
				Centroid: models.Point{Latitude: centroidWGS[1], Longitude: centroidWGS[0]},
				Count:    c.count,
			})
		}
		return &VisitationHolder{Body: &visitation}, nil
	})
}
