package stores

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
)

type DetectionStore Store

func NewDetectionStore(db *sql.DB) *DetectionStore {
	s := DetectionStore{
		relationalDB: db,
		query: `
		SELECT d."ID", d."location", d."start", d."end", d."deploymentID", d."sensorType", d."uri", s."ID", s."name", s."commonName", s."variant", u."ID", u."name"
		FROM "detection" d
		INNER JOIN "species" s ON s."ID" = d."speciesID"
		INNER JOIN "user" u ON u."ID" = d."userID"
		`,
	}
	return &s
}

func (s *DetectionStore) process(rows *sql.Rows, err error) ([]models.Detection, error) {
	if err != nil {
		return nil, err
	}
	detections := make([]models.Detection, 0)
	for rows.Next() {
		var d models.Detection
		if err := rows.Scan(&d.ID, &d.Location, &d.Start, &d.End, &d.DeploymentID, &d.SensorType, &d.URI, &d.Species.ID, &d.Species.Name, &d.Species.CommonName, &d.Species.Variant, &d.User.ID, &d.User.Name); err != nil {
			return nil, err
		}
		a, err := NewDetectionAnimalStore(s.relationalDB).GetAllForDetection(d.ID) // Potential performance issue, as it is being called inside a loop.
		if err != nil {
			return nil, err
		}
		d.Animals = a
		detections = append(detections, d)
	}
	return detections, nil
}

func (s *DetectionStore) Get(detectionID string) (*models.Detection, error) {
	query := s.query + `
		WHERE d."ID" = $1
	`
	rows, err := s.relationalDB.Query(query, detectionID)
	result, err := s.process(rows, err)
	if err != nil {
		return nil, err
	}
	if len(result) != 1 {
		return nil, nil
	}
	return &result[0], nil
}

func (s *DetectionStore) GetAll() ([]models.Detection, error) {
	query := s.query + `
		ORDER BY d."timestamp" DESC
		`
	rows, err := s.relationalDB.Query(query)
	return s.process(rows, err)
}

func (s *DetectionStore) Add(userID string, detection models.DetectionRecord) (*models.Detection, error) {
	species, err := NewSpeciesStore(s.relationalDB).GetByName(detection.SpeciesName)
	if err != nil {
		return nil, err
	}
	if species == nil {
		return nil, &ErrRecordInattainable{message: "no species with name " + detection.SpeciesName + " exists"}
	}
	query := `
		INSERT INTO "detection"("userID", "location", "start", "end", "deploymentID", "sensorType", "uri", "speciesID") VALUES($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING "ID"
	`
	var id string
	row := s.relationalDB.QueryRow(query, userID, detection.Location, detection.Start, detection.End, detection.DeploymentID, detection.SensorType, detection.URI, species.ID)
	if err := row.Scan(&id); err != nil {
		return nil, err
	}
	if err := NewDetectionAnimalStore(s.relationalDB).addMany(detection.Animals, id); err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *DetectionStore) GetFiltered(area *models.Circle, startedAfter *time.Time, endedBefore *time.Time) ([]models.Detection, error) {
	query := s.query
	args := make([]any, 0)
	whereDone := false
	if area != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `$` + strconv.Itoa(len(args)+1) + `::circle @> d."location"`
		args = append(args, area)
	}
	if startedAfter != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `d."start" > $` + strconv.Itoa(len(args)+1)
		args = append(args, startedAfter)
	}
	if endedBefore != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `d."end" < $` + strconv.Itoa(len(args)+1)
		args = append(args, endedBefore)
	}
	rows, err := s.relationalDB.Query(query, args...)
	return s.process(rows, err)
}
