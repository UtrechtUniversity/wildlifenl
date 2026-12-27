package models

import (
	"time"
)

type DetectionRecord struct {
	ID             string            `json:"ID" format:"uuid" readOnly:"true" doc:"The ID of this detection."`
	SpeciesName    string            `json:"speciesName" minLength:"2" writeOnly:"true" required:"true" doc:"The scientific binomial name of the species of the detected animal(s)."`
	SpeciesVariant *string           `json:"speciesVariant,omitempty" writeOnly:"true" doc:"The optional variant of the species of the detected animal(s)."`
	DeploymentID   string            `json:"deploymentID" minLength:"2" doc:"The deployment identification for the sensor that made this detection."`
	SensorType     *string           `json:"sensorType" enum:"visual,acoustic,motion,radio,chemical,other" doc:"The type of the sensor that made this detection."`
	Location       Point             `json:"location" doc:"The location that the detection happened at."`
	Start          time.Time         `json:"start" format:"date-time" doc:"The moment the detection started."`
	End            time.Time         `json:"end" format:"date-time" doc:"The moment the detection ended."`
	URI            *string           `json:"uri,omitempty" format:"uri" doc:"The URI to view this detection in a publicly available external system."`
	Animals        []DetectionAnimal `json:"animals,omitempty" required:"true" doc:"Information on the animals involved in this detection."`
}

type Detection struct {
	DetectionRecord
	Species  *Species `json:"species,omitempty" doc:"The species of the animal(s) involved in this detection."`
	User     User     `json:"user" doc:"The data-system account that provided this detection."`
	Accuracy float64  `json:"accuracy" doc:"The approximate difference in metres between the reported location and the actual location of the detection."`
}
