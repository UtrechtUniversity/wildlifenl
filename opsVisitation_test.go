package wildlifenl

import (
	"math"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/project"
)

func toWGS84(x, y float64) orb.Point {
	return project.Point(orb.Point{x, y}, project.Mercator.ToWGS84)
}

func TestVisitationGridRoundsUp(t *testing.T) {
	g := newVisitationGrid(orb.Bound{Min: orb.Point{1000, 2000}, Max: orb.Point{1250, 2101}}, 100)
	if g.nx != 3 || g.ny != 2 {
		t.Fatalf("got %d x %d cells, want 3 x 2", g.nx, g.ny)
	}
}

func TestVisitationGridLocate(t *testing.T) {
	g := newVisitationGrid(orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{250, 101}}, 100)
	tests := []struct {
		name   string
		x, y   float64
		ix, iy int
		ok     bool
	}{
		{"first cell", 50, 50, 0, 0, true},
		{"just before a shared edge", 99.99, 50, 0, 0, true},
		{"just after a shared edge", 100.01, 50, 1, 0, true},
		{"last cells beyond the living lab", 299, 199, 2, 1, true},
		{"left of the grid", -1, 50, 0, 0, false},
		{"below the grid", 50, -1, 0, 0, false},
		{"right of the grid", 301, 50, 0, 0, false},
		{"above the grid", 50, 201, 0, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ix, iy, ok := g.locate(toWGS84(test.x, test.y))
			if ok != test.ok || ok && (ix != test.ix || iy != test.iy) {
				t.Errorf("got (%d, %d, %t), want (%d, %d, %t)", ix, iy, ok, test.ix, test.iy, test.ok)
			}
		})
	}
}

func TestVisitationGridCellsAreHalfOpen(t *testing.T) {
	p := orb.Point{5.1, 52.1}
	m := project.Point(p, project.WGS84.ToMercator) // Derive the grids from the projected point, so that it lies exactly on an edge.

	g := visitationGrid{minX: m[0], minY: m[1], cellSize: 100, nx: 1, ny: 1}
	if ix, iy, ok := g.locate(p); !ok || ix != 0 || iy != 0 {
		t.Errorf("point on the lower edges: got (%d, %d, %t), want (0, 0, true)", ix, iy, ok)
	}
	if !g.bound().Contains(p) {
		t.Error("bound does not contain the point on the lower edges")
	}
	g = visitationGrid{minX: 0, minY: m[1], cellSize: m[0], nx: 1, ny: 1}
	if _, _, ok := g.locate(p); ok {
		t.Error("point on the right edge of the last column was located in the grid")
	}
	g = visitationGrid{minX: m[0], minY: 0, cellSize: m[1], nx: 1, ny: 1}
	if _, _, ok := g.locate(p); ok {
		t.Error("point on the upper edge of the last row was located in the grid")
	}
}

// Every point the grid counts must also pass the database filter, otherwise visits would silently disappear.
func TestVisitationGridBoundContainsLocatedPoints(t *testing.T) {
	corners := []orb.Bound{ // Synthetic areas in WGS84, north-east, south-west, south-east and around the origin.
		{Min: orb.Point{5.1, 52.1}, Max: orb.Point{5.1234567, 52.1234567}},
		{Min: orb.Point{-5.1234567, -52.1234567}, Max: orb.Point{-5.1, -52.1}},
		{Min: orb.Point{150.1, -30.1}, Max: orb.Point{150.1234567, -30.0123456}},
		{Min: orb.Point{-0.0123456, -0.0123456}, Max: orb.Point{0.0123456, 0.0123456}},
	}
	for _, corner := range corners {
		area := orb.Bound{
			Min: project.Point(corner.Min, project.WGS84.ToMercator),
			Max: project.Point(corner.Max, project.WGS84.ToMercator),
		}
		for _, cellSize := range []float64{20, 33.3, 1000, 10000} {
			g := newVisitationGrid(area, cellSize)
			bound := g.bound()
			lower := toWGS84(g.minX, g.minY)
			upper := toWGS84(g.minX+float64(g.nx)*cellSize, g.minY+float64(g.ny)*cellSize)

			// Try the grid edges and their neighbouring floating-point values, combined with the middle of the grid.
			longitudes := []float64{(lower[0] + upper[0]) / 2}
			latitudes := []float64{(lower[1] + upper[1]) / 2}
			for _, edge := range []orb.Point{lower, upper, corner.Min, corner.Max} {
				for _, direction := range []float64{math.Inf(-1), math.Inf(1)} {
					longitude, latitude := edge[0], edge[1]
					for range 10 {
						longitudes = append(longitudes, longitude)
						latitudes = append(latitudes, latitude)
						longitude = math.Nextafter(longitude, direction)
						latitude = math.Nextafter(latitude, direction)
					}
				}
			}
			located := 0
			for _, longitude := range longitudes {
				for _, latitude := range latitudes {
					p := orb.Point{longitude, latitude}
					if _, _, ok := g.locate(p); !ok {
						continue
					}
					located++
					if !bound.Contains(p) {
						t.Errorf("cell size %v: counted point %v is outside bound %v", cellSize, p, bound)
					}
				}
			}
			if located == 0 {
				t.Errorf("cell size %v: no point was located in the grid", cellSize)
			}
		}
	}
}

func TestVisitationGridBoundCoversLastCellsBeyondLivingLab(t *testing.T) {
	// The centroid of the last cell, at 1500 meters, is inside this area, so the cell is kept and its visits count.
	area := orb.Bound{Min: orb.Point{600000, 6800000}, Max: orb.Point{601650, 6801650}}
	g := newVisitationGrid(area, 1000)
	p := toWGS84(601900, 6801900)
	if _, _, ok := g.locate(p); !ok {
		t.Fatal("point in the last cell was not located")
	}
	if !g.bound().Contains(p) {
		t.Error("bound does not contain a point in the last cell")
	}
}

func TestVisitationGridBoundReachesPoles(t *testing.T) {
	tests := []struct {
		name  string
		area  orb.Bound
		polar []float64
	}{
		{"north", orb.Bound{Min: orb.Point{5, 84.9}, Max: orb.Point{5.1, 86}}, []float64{85.06, 89, 90}},
		{"south", orb.Bound{Min: orb.Point{5, -86}, Max: orb.Point{5.1, -84.9}}, []float64{-85.06, -89, -90}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// The area is cut off at about 85.05 degrees, 192 kilometers from 84.9 in projected meters, so the last row is not a full cell.
			g := newVisitationGrid(project.Bound(test.area, project.WGS84.ToMercator), 7000)
			for _, latitude := range test.polar {
				p := orb.Point{5.05, latitude}
				if _, _, ok := g.locate(p); !ok {
					t.Errorf("point %v was not located", p)
				}
				if !g.bound().Contains(p) {
					t.Errorf("bound %v does not contain counted point %v", g.bound(), p)
				}
			}
		})
	}
}

func TestVisitationGridBoundExcludesDistantPoints(t *testing.T) {
	g := newVisitationGrid(orb.Bound{Min: orb.Point{600000, 6800000}, Max: orb.Point{601050, 6801050}}, 1000)
	for _, p := range []orb.Point{toWGS84(599990, 6800500), toWGS84(602010, 6800500), toWGS84(600500, 6799990), toWGS84(600500, 6802010)} {
		if g.bound().Contains(p) {
			t.Errorf("bound contains distant point %v", p)
		}
	}
}
