package stores

import (
	"context"
	"database/sql"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
	"github.com/UtrechtUniversity/wildlifenl/timeseries"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
)

type TrackingReadingStore Store

func NewTrackingReadingStore(relationalDB *sql.DB, timeseriesDB *timeseries.Timeseries) *TrackingReadingStore {
	s := TrackingReadingStore{
		relationalDB: relationalDB,
		timeseriesDB: timeseriesDB,
		query: `
			from(bucket: "humans")
			|> range(start: -5y)
			|> filter(fn: (r) => r._measurement == "human")
		`,
	}
	return &s
}

func (s *TrackingReadingStore) process(records *api.QueryTableResult) ([]models.TrackingReading, error) {
	readings := make(map[string]map[time.Time]*models.TrackingReading)
	for records.Next() {
		r := records.Record()
		userID, ok := r.Values()["userID"].(string)
		if !ok {
			continue
		}
		sensor, ok := readings[userID]
		if !ok {
			sensor = make(map[time.Time]*models.TrackingReading)
			readings[userID] = sensor
		}
		reading, ok := sensor[r.Time()]
		if !ok {
			reading = &models.TrackingReading{}
			sensor[r.Time()] = reading
		}
		switch r.Field() {
		case "latitude":
			reading.Location.Latitude = r.Value().(float64)
		case "longitude":
			reading.Location.Longitude = r.Value().(float64)
		case "": // A pivoted record holds both fields as columns.
			reading.Location.Latitude, _ = r.Values()["latitude"].(float64)
			reading.Location.Longitude, _ = r.Values()["longitude"].(float64)
		}
	}
	if err := records.Err(); err != nil {
		return nil, err
	}
	results := make([]models.TrackingReading, 0)
	for userID, timedReading := range readings {
		for time, reading := range timedReading {
			reading.UserID = userID
			reading.Timestamp = time
			results = append(results, *reading)
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Timestamp.After(results[j].Timestamp) })
	return results, nil
}

func (s *TrackingReadingStore) Add(userID string, trackingReading *models.TrackingReadingRecord) (*models.TrackingReading, error) {
	fields := make(map[string]any)
	fields["latitude"] = trackingReading.Location.Latitude
	fields["longitude"] = trackingReading.Location.Longitude
	writer := s.timeseriesDB.Writer("humans")
	tags := map[string]string{
		"userID": userID,
	}
	point := write.NewPoint("human", tags, fields, trackingReading.Timestamp.Local())
	if err := writer.WritePoint(context.Background(), point); err != nil {
		return nil, err
	}
	_, err := NewUserStore(s.relationalDB).UpdateLocation(userID, trackingReading.Location, trackingReading.Timestamp)
	if err != nil {
		return nil, err
	}
	trackingReading.UserID = userID
	return &models.TrackingReading{TrackingReadingRecord: *trackingReading}, nil
}

func (s *TrackingReadingStore) GetForUser(userID string) ([]models.TrackingReading, error) {
	query := s.query + `
		|> filter(fn: (r) => r.userID == "` + userID + `")
	`
	reader := s.timeseriesDB.Reader()
	records, err := reader.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer records.Close()
	return s.process(records)
}

func (s *TrackingReadingStore) GetForTimespan(start time.Time, end time.Time) ([]models.TrackingReading, error) {
	query := `
	from(bucket: "humans")
		|> range(start: ` + start.Format(time.RFC3339) + `, stop: ` + end.Format(time.RFC3339) + `)
		|> filter(fn: (r) => r._measurement == "human")
	`
	reader := s.timeseriesDB.Reader()
	records, err := reader.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer records.Close()
	return s.process(records)
}

// GetForTimespanWithin returns the readings within a time span whose location lies within the bound (WGS84, edges included).
func (s *TrackingReadingStore) GetForTimespanWithin(start time.Time, end time.Time, bound orb.Bound) ([]models.TrackingReading, error) {
	reader := s.timeseriesDB.Reader()
	records, err := reader.Query(context.Background(), timespanWithinQuery(start, end, bound))
	if err != nil {
		return nil, err
	}
	defer records.Close()
	return s.process(records)
}

func timespanWithinQuery(start time.Time, end time.Time, bound orb.Bound) string {
	return `
	from(bucket: "humans")
		|> range(start: ` + start.Format(time.RFC3339) + `, stop: ` + end.Format(time.RFC3339) + `)
		|> filter(fn: (r) => r._measurement == "human")
	` + boundFilter(bound)
}

// boundFilter pivots first, because latitude and longitude are stored as separate records and can only be compared together once they share a row.
func boundFilter(bound orb.Bound) string {
	format := func(v float64) string {
		s := strconv.FormatFloat(v, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0" // Flux reads a number without a decimal point as an integer, while the coordinates are floats.
		}
		return s
	}
	return `
			|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
			|> filter(fn: (r) => r.longitude >= ` + format(bound.Min[0]) + ` and r.longitude <= ` + format(bound.Max[0]) + ` and r.latitude >= ` + format(bound.Min[1]) + ` and r.latitude <= ` + format(bound.Max[1]) + `)
		`
}

func (s *TrackingReadingStore) GetByExperiment(experimentID string) ([]models.TrackingReading, error) {
	experiment, err := NewExperimentStore(s.relationalDB).Get(experimentID)
	if err != nil {
		return nil, err
	}
	if experiment == nil {
		return nil, &ErrRecordInattainable{message: "experiment was not found"}
	}
	if !experiment.Start.Before(time.Now()) { // The timeseries database rejects an empty range.
		return make([]models.TrackingReading, 0), nil
	}
	stop := "now()"
	if experiment.End != nil {
		stop = `time(v: "` + experiment.End.Add(time.Nanosecond).UTC().Format(time.RFC3339Nano) + `")` // The range stop is exclusive, so move it just past the end of the experiment.
	}
	query := `
	from(bucket: "humans")
		|> range(start: time(v: "` + experiment.Start.UTC().Format(time.RFC3339Nano) + `"), stop: ` + stop + `)
		|> filter(fn: (r) => r._measurement == "human")
	`
	var ring orb.Ring
	if experiment.LivingLab != nil {
		for _, p := range experiment.LivingLab.Definition {
			ring = append(ring, orb.Point{p.Longitude, p.Latitude})
		}
		ring = append(ring, ring[0])
		// The timeseries database can only filter on the bounding box of the living lab, the exact check against its polygon follows below.
		query += boundFilter(ring.Bound())
	}
	reader := s.timeseriesDB.Reader()
	records, err := reader.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer records.Close()
	readings, err := s.process(records)
	if err != nil {
		return nil, err
	}
	if ring == nil {
		return readings, nil
	}
	result := make([]models.TrackingReading, 0)
	for _, r := range readings {
		if planar.RingContains(ring, orb.Point{r.Location.Longitude, r.Location.Latitude}) {
			result = append(result, r)
		}
	}
	return result, nil
}
