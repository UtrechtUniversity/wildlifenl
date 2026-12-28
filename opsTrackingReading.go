package wildlifenl

import (
	"context"
	"net/http"
	"time"

	"github.com/UtrechtUniversity/wildlifenl/models"
	"github.com/UtrechtUniversity/wildlifenl/stores"
	"github.com/danielgtaylor/huma/v2"
)

type TrackingReadingHolder struct {
	Body *models.TrackingReading `json:"trackingReading"`
}

type TrackingReadingsHolder struct {
	Body []models.TrackingReading `json:"trackingReadings"`
}

type TrackingReadingAddInput struct {
	Input
	Body *models.TrackingReadingRecord `json:"trackingReading"`
}

type trackingReadingOperations Operations

func newTrackingReadingOperations() *trackingReadingOperations {
	return &trackingReadingOperations{Endpoint: "tracking-reading"}
}

func (o *trackingReadingOperations) RegisterAdd(api huma.API) {
	name := "Add TrackingReading"
	description := "Submit a new tracking reading."
	path := "/" + o.Endpoint + "/"
	scopes := []string{}
	method := http.MethodPost
	huma.Register(api, huma.Operation{
		OperationID: name, Summary: name, Path: path, Method: method, Tags: []string{o.Endpoint}, Description: generateDescription(description, scopes), Security: []map[string][]string{{"auth": scopes}},
	}, func(ctx context.Context, input *TrackingReadingAddInput) (*TrackingReadingHolder, error) {
		if !input.Body.Timestamp.Before(time.Now()) {
			return nil, huma.Error400BadRequest("timestamp must be before now " + time.Now().Format(time.RFC3339))
		}
		trackingReading, err := stores.NewTrackingReadingStore(relationalDB, timeseriesDB).Add(input.credential.UserID, input.Body)
		if err != nil {
			return nil, handleError(err)
		}

		// Add Tracking-Reading -> Create Conveyance.
		conveyance, err := stores.NewConveyanceStore(relationalDB).AddForTrackingReading(trackingReading)
		if err != nil {
			return nil, handleError(err)
		}
		trackingReading.Conveyance = conveyance
		if trackingReading.Conveyance != nil && trackingReading.Conveyance.Detection != nil {
			latitude, longitude, accuracy, err := geo.fuzzLocation(trackingReading.Conveyance.Detection.Location.Latitude, trackingReading.Conveyance.Detection.Location.Longitude, 0, 0)
			if err != nil {
				return nil, handleError(err)
			}
			trackingReading.Conveyance.Detection.Location.Latitude = latitude
			trackingReading.Conveyance.Detection.Location.Longitude = longitude
			trackingReading.Conveyance.Detection.Accuracy = accuracy
		}
		vicinity, err := geo.GetVicinity(trackingReading.Location.Latitude, trackingReading.Location.Longitude)
		if err != nil {
			return nil, handleError(err)
		}
		trackingReading.Vicinity = vicinity

		return &TrackingReadingHolder{Body: trackingReading}, nil
	})
}

func (o *trackingReadingOperations) RegisterGetMine(api huma.API) {
	name := "Get My TrackingReadings"
	description := "Retrieve my tracking readings."
	path := "/" + o.Endpoint + "s/me/"
	scopes := []string{}
	method := http.MethodGet
	huma.Register(api, huma.Operation{
		OperationID: name, Summary: name, Path: path, Method: method, Tags: []string{o.Endpoint}, Description: generateDescription(description, scopes), Security: []map[string][]string{{"auth": scopes}},
	}, func(ctx context.Context, input *Input) (*TrackingReadingsHolder, error) {
		trackingReadings, err := stores.NewTrackingReadingStore(relationalDB, timeseriesDB).GetForUser(input.credential.UserID)
		if err != nil {
			return nil, handleError(err)
		}
		return &TrackingReadingsHolder{Body: trackingReadings}, nil
	})
}

func (o *trackingReadingOperations) RegisterGetByExperiment(api huma.API) {
	name := "Get All TrackingReadings By Experiment"
	description := "Retrieve all tracking readings that have a spatiotemporal overlap with an experiment. A tracking reading overlaps temporally if its timestamp falls within the timespan of the experiment, and spatially if its location is within the living lab of the experiment. If the experiment is not bound to a living lab, every tracking reading has a spatial overlap with it."
	path := "/" + o.Endpoint + "s/experiment/{id}"
	scopes := []string{"researcher"}
	method := http.MethodGet
	huma.Register(api, huma.Operation{
		OperationID: name, Summary: name, Path: path, Method: method, Tags: []string{o.Endpoint}, Description: generateDescription(description, scopes), Security: []map[string][]string{{"auth": scopes}},
	}, func(ctx context.Context, input *struct {
		ID string `path:"id" format:"uuid" doc:"The ID of the experiment to retrieve tracking readings for."`
	}) (*TrackingReadingsHolder, error) {
		trackingReadings, err := stores.NewTrackingReadingStore(relationalDB, timeseriesDB).GetByExperiment(input.ID)
		if err != nil {
			return nil, handleError(err)
		}
		return &TrackingReadingsHolder{Body: trackingReadings}, nil
	})
}
