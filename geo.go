package wildlifenl

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
	"github.com/UtrechtUniversity/wildlifenl/stores"
)

type Geo struct {
	vicinityRadiusMetres       int
	vicinityHours              int
	minimumTimeAgoMinutes      int
	minimumFuzzyAccuracyMetres int
	maximumFuzzyAccuracyMetres int
}

func newGeo(vicinityRadiusMetres, vicinityHours, minimumTimeAgoMinutes, minimumFuzzyAccuracyMetres, maximumFuzzyAccuracyMetres int) *Geo {
	geo := Geo{
		vicinityRadiusMetres:       vicinityRadiusMetres,
		vicinityHours:              vicinityHours,
		minimumTimeAgoMinutes:      minimumTimeAgoMinutes,
		minimumFuzzyAccuracyMetres: minimumFuzzyAccuracyMetres,
		maximumFuzzyAccuracyMetres: maximumFuzzyAccuracyMetres,
	}
	return &geo
}

func (g *Geo) GetVicinity(latitude, longitude float64) (*models.Vicinity, error) {
	vicinity := new(models.Vicinity)
	area := models.Circle{
		Location: models.Point{
			Latitude:  latitude,
			Longitude: longitude,
		},
		Radius: float64(g.vicinityRadiusMetres),
	}
	before := time.Now().Add(-time.Duration(g.minimumTimeAgoMinutes) * time.Minute)
	after := before.Add(-time.Duration(g.vicinityHours) * time.Hour)

	animals, err := stores.NewAnimalStore(relationalDB, timeseriesDB).GetFiltered(&area, &after, &before)
	if err != nil {
		return nil, err
	}
	vicinity.Animals = animals

	interactions, err := stores.NewInteractionStore(relationalDB).GetFiltered(&area, &after, &before)
	if err != nil {
		return nil, err
	}
	vicinity.Interactions = interactions

	detections, err := stores.NewDetectionStore(relationalDB).GetFiltered(&area, &after, &before)
	if err != nil {
		return nil, err
	}
	vicinity.Detections = make([]models.Detection, 0)
	for _, d := range detections {
		lat, lon, a, err := g.fuzzLocation(d.Location.Latitude, d.Location.Longitude, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("cannot fuzzy the location: %w", err)
		}
		d.Location.Latitude = lat
		d.Location.Longitude = lon
		d.Accuracy = a
		vicinity.Detections = append(vicinity.Detections, d)
	}
	return vicinity, nil
}

func (g *Geo) fuzzLocation(latitude, longitude, accuracy, minAccuracy float64) (float64, float64, float64, error) {
	if latitude < -90 || latitude > 90 {
		return 0, 0, 0, errors.New("latitude must be between -90 and 90")
	}
	if longitude < -180 || longitude > 180 {
		return 0, 0, 0, errors.New("longitude must be between -180 and 180")
	}
	if accuracy < 0 || minAccuracy < 0 {
		return 0, 0, 0, errors.New("accuracies must be non-negative")
	}
	minMoveMeters := float64(g.minimumFuzzyAccuracyMetres)
	maxMoveMeters := float64(g.maximumFuzzyAccuracyMetres)
	if minMoveMeters < 0 || maxMoveMeters < minMoveMeters {
		return 0, 0, 0, errors.New("movement distances must be non-negative, and maxMoveMeters must be at least minMoveMeters")
	}
	u := rand.Float64()
	distance := math.Sqrt(minMoveMeters*minMoveMeters + u*(maxMoveMeters*maxMoveMeters-minMoveMeters*minMoveMeters))
	bearing := 2 * math.Pi * rand.Float64()

	lat1 := latitude * math.Pi / 180
	lon1 := longitude * math.Pi / 180
	angularDistance := distance / 6371000 // earth radius in metres

	lat2 := math.Asin(math.Sin(lat1)*math.Cos(angularDistance) + math.Cos(lat1)*math.Sin(angularDistance)*math.Cos(bearing))
	lon2 := lon1 + math.Atan2(math.Sin(bearing)*math.Sin(angularDistance)*math.Cos(lat1), math.Cos(angularDistance)-math.Sin(lat1)*math.Sin(lat2))

	newLatitude := lat2 * 180 / math.Pi
	newLongitude := math.Mod(lon2*180/math.Pi+540, 360) - 180
	newAccuracy := math.Max(minAccuracy, accuracy+distance)
	return newLatitude, newLongitude, newAccuracy, nil
}
