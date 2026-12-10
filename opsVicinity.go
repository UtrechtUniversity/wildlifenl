package wildlifenl

import (
	"context"
	"net/http"
	"strconv"

	"github.com/UtrechtUniversity/wildlifenl/models"
	"github.com/UtrechtUniversity/wildlifenl/stores"
	"github.com/danielgtaylor/huma/v2"
)

type VicinityHolder struct {
	Body *models.Vicinity `json:"vicinity"`
}

type vicinityOperations Operations

func newVicinityOperations() *vicinityOperations {
	return &vicinityOperations{Endpoint: "vicinity"}
}

func (o *vicinityOperations) RegisterGetMine(api huma.API) {
	name := "Get My Vicinity"
	description := "Retrieve all Animals, Interactions and Detections in the vicinity of the current user. Vicinity is configured as a circular area of ~" + strconv.Itoa(2*geo.vicinityRadiusMetres) + " metres diameter around the user's current location, and a timespan of " + strconv.Itoa(geo.vicinityHours) + " hours since " + strconv.Itoa(geo.minimumTimeAgoMinutes) + " minutes ago."
	path := "/" + o.Endpoint + "/me/"
	scopes := []string{}
	method := http.MethodGet
	huma.Register(api, huma.Operation{
		OperationID: name, Summary: name, Path: path, Method: method, Tags: []string{o.Endpoint}, Description: generateDescription(description, scopes), Security: []map[string][]string{{"auth": scopes}},
	}, func(ctx context.Context, input *Input) (*VicinityHolder, error) {
		vicinity := new(models.Vicinity)
		profile, err := stores.NewProfileStore(relationalDB).Get(input.credential.UserID)
		if err != nil {
			return nil, handleError(err)
		}
		if profile.Location != nil {
			vicinity, err = geo.GetVicinity(profile.Location.Latitude, profile.Location.Longitude)
			if err != nil {
				return nil, handleError(err)
			}
		}
		return &VicinityHolder{Body: vicinity}, nil
	})
}
