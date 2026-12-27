package stores

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
)

type InteractionStore Store

func NewInteractionStore(db *sql.DB) *InteractionStore {
	s := InteractionStore{
		relationalDB: db,
		query: `
		SELECT i."ID", i."timestamp", i."notes", i."location", i."moment", i."place", s."ID", s."name", s."commonName", s."variant", u."ID", u."name", t."ID", t."name", t."description", COALESCE(sr."humanActivity", ''), COALESCE(sr."humanActivityOther", ''), COALESCE(sr."perceivedAnimalActivity", ''), COALESCE(sr."perceivedAnimalActivityOther", ''), COALESCE(dr."belonging",''), COALESCE(dr."perceivedLoss", ''), COALESCE(dr."preventiveMeasures", 0::boolean), COALESCE(dr."preventiveMeasuresDescription",''), COALESCE(cr."estimatedDamage",0), COALESCE(cr."severity",''), COALESCE(q."ID",'00000000-0000-0000-0000-000000000000'), COALESCE(q."name",''), COALESCE(q."identifier",''), COALESCE(e."ID",'00000000-0000-0000-0000-000000000000'), COALESCE(e."name",''), COALESCE(e."start",'2000-01-01'), COALESCE(e."end",'2000-01-01'), COALESCE(eu."ID",'00000000-0000-0000-0000-000000000000'), COALESCE(eu."name",'')
		FROM "interaction" i
		INNER JOIN "species" s ON s."ID" = i."speciesID"
		INNER JOIN "user" u ON u."ID" = i."userID"
		INNER JOIN "interactionType" t ON t."ID" = i."typeID"
		LEFT JOIN "sightingReport" sr ON i."ID" = sr."interactionID" AND i."typeID" = 1
		LEFT JOIN "damageReport" dr ON i."ID" = dr."interactionID" AND i."typeID" = 2
		LEFT JOIN "collisionReport" cr ON i."ID" = cr."interactionID" AND i."typeID" = 3
		LEFT JOIN "questionnaire" q ON q."ID" = i."questionnaireID"
		LEFT JOIN "experiment" e ON e."ID" = q."experimentID"
		LEFT JOIN "user" eu ON eu."ID" = e."userID"
		`,
	}
	return &s
}

func (s *InteractionStore) process(rows *sql.Rows, err error) ([]models.Interaction, error) {
	if err != nil {
		return nil, err
	}
	interactions := make([]models.Interaction, 0)
	for rows.Next() {
		var i models.Interaction
		var sr models.SightingReport
		var dr models.DamageReport
		var cr models.CollisionReport
		var q models.Questionnaire
		if err := rows.Scan(&i.ID, &i.Timestamp, &i.Notes, &i.Location, &i.Moment, &i.Place, &i.Species.ID, &i.Species.Name, &i.Species.CommonName, &i.Species.Variant, &i.User.ID, &i.User.Name, &i.Type.ID, &i.Type.Name, &i.Type.Description, &sr.HumanActivity, &sr.HumanActivityOther, &sr.PerceivedAnimalActivity, &sr.PerceivedAnimalActivityOther, &dr.Belonging, &dr.PerceivedLoss, &dr.PreventiveMeasures, &dr.PreventiveMeasuresDescription, &cr.EstimatedDamage, &cr.Severity, &q.ID, &q.Name, &q.Identifier, &q.Experiment.ID, &q.Experiment.Name, &q.Experiment.Start, &q.Experiment.End, &q.Experiment.User.ID, &q.Experiment.User.Name); err != nil {
			return nil, err
		}
		if i.Type.ID == 1 {
			involvedAnimals, err := NewAnimalInfoStore(s.relationalDB).GetAllForInteraction(i.ID) // possible performance issue because it is being called in a loop.
			if err != nil {
				return nil, err
			}
			sr.InvolvedAnimals = involvedAnimals
			i.ReportOfSighting = &sr
		}
		if i.Type.ID == 2 {
			i.ReportOfDamage = &dr
		}
		if i.Type.ID == 3 {
			involvedAnimals, err := NewAnimalInfoStore(s.relationalDB).GetAllForInteraction(i.ID) // possible performance issue because it is being called in a loop.
			if err != nil {
				return nil, err
			}
			cr.InvolvedAnimals = involvedAnimals
			i.ReportOfCollision = &cr
		}
		if q.ID != "00000000-0000-0000-0000-000000000000" {
			q.InteractionType = i.Type
			i.Questionnaire = &q
		}
		interactions = append(interactions, i)
	}
	return interactions, nil
}

func (s *InteractionStore) Get(interactionID string) (*models.Interaction, error) {
	query := s.query + `
		WHERE i."ID" = $1
		`
	rows, err := s.relationalDB.Query(query, interactionID)
	result, err := s.process(rows, err)
	if err != nil {
		return nil, err
	}
	if len(result) != 1 {
		return nil, nil
	}
	return &result[0], nil
}

func (s *InteractionStore) GetAll() ([]models.Interaction, error) {
	rows, err := s.relationalDB.Query(s.query)
	return s.process(rows, err)
}

func (s *InteractionStore) Add(userID string, interaction *models.InteractionRecord) (*models.Interaction, error) {
	query := `
		INSERT INTO "interaction"("notes", "location", "moment", "place", "speciesID", "userID", "typeID") VALUES($1, $2, $3, $4, $5, $6, $7)
		RETURNING "ID"
	`
	var id string
	row := s.relationalDB.QueryRow(query, interaction.Notes, interaction.Location, interaction.Moment, interaction.Place, interaction.SpeciesID, userID, interaction.TypeID)
	if err := row.Scan(&id); err != nil {
		return nil, err
	}
	switch interaction.TypeID {
	case 1:
		query = `
			INSERT INTO "sightingReport" ("interactionID", "humanActivity", "humanActivityOther", "perceivedAnimalActivity", "perceivedAnimalActivityOther") VALUES ($1, $2, $3, $4, $5)
		`
		if _, err := s.relationalDB.Exec(query, id, interaction.ReportOfSighting.HumanActivity, interaction.ReportOfSighting.HumanActivityOther, interaction.ReportOfSighting.PerceivedAnimalActivity, interaction.ReportOfSighting.PerceivedAnimalActivityOther); err != nil {
			return nil, err
		}
		if err := NewAnimalInfoStore(s.relationalDB).addMany(interaction.ReportOfSighting.InvolvedAnimals, id); err != nil {
			return nil, err
		}
	case 2:
		query = `
			INSERT INTO "damageReport" ("interactionID", "belonging", "perceivedLoss", "preventiveMeasures", "preventiveMeasuresDescription") VALUES ($1, $2, $3, $4, $5)
		`
		if _, err := s.relationalDB.Exec(query, id, interaction.ReportOfDamage.Belonging, interaction.ReportOfDamage.PerceivedLoss, interaction.ReportOfDamage.PreventiveMeasures, interaction.ReportOfDamage.PreventiveMeasuresDescription); err != nil {
			return nil, err
		}
	case 3:
		query = `
			INSERT INTO "collisionReport" ("interactionID", "estimatedDamage", "severity") VALUES ($1, $2, $3)
		`
		if _, err := s.relationalDB.Exec(query, id, interaction.ReportOfCollision.EstimatedDamage, interaction.ReportOfCollision.Severity); err != nil {
			return nil, err
		}
		if err := NewAnimalInfoStore(s.relationalDB).addMany(interaction.ReportOfCollision.InvolvedAnimals, id); err != nil {
			return nil, err
		}
	}
	return s.Get(id)
}

func (s *InteractionStore) GetByUser(userID string) ([]models.Interaction, error) {
	query := s.query + `
		WHERE u."ID" = $1
		ORDER BY i."timestamp" DESC
		`
	rows, err := s.relationalDB.Query(query, userID)
	return s.process(rows, err)
}

func (s *InteractionStore) GetFiltered(area *models.Circle, isAfter *time.Time, isBefore *time.Time) ([]models.Interaction, error) {
	query := s.query
	args := make([]any, 0)
	whereDone := false
	if area != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `$` + strconv.Itoa(len(args)+1) + `::circle @> i."location"`
		args = append(args, area)
	}
	if isAfter != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `i."moment" > $` + strconv.Itoa(len(args)+1)
		args = append(args, isAfter)
	}
	if isBefore != nil {
		and := " AND "
		if !whereDone {
			and = " WHERE "
			whereDone = true
		}
		query += and + `i."moment" < $` + strconv.Itoa(len(args)+1)
		args = append(args, isBefore)
	}
	rows, err := s.relationalDB.Query(query, args...)
	return s.process(rows, err)
}

func (s *InteractionStore) GetByExperiment(experimentID string) ([]models.Interaction, error) {
	experiment, err := NewExperimentStore(s.relationalDB).Get(experimentID)
	if err != nil {
		return nil, err
	}
	if experiment == nil {
		return nil, &ErrRecordInattainable{message: "experiment was not found"}
	}
	query := s.query + `
		WHERE (
			i."moment" > (SELECT "start" FROM "experiment" WHERE "ID" = $1)
			AND
			i."moment" < (SELECT "end" FROM "experiment" WHERE "ID" = $2)
		) AND (
			(SELECT "livingLabID" FROM "experiment" WHERE "ID" = $3) IS NULL
			OR
			i."place" <@ (SELECT l."definition" FROM "experiment" e LEFT JOIN "livingLab" l ON e."livingLabID" = l."ID" WHERE e."ID" = $4)
		)`
	rows, err := s.relationalDB.Query(query, experimentID, experimentID, experimentID, experimentID)
	result, err := s.process(rows, err)
	if err != nil {
		return nil, err
	}
	return result, nil
}
