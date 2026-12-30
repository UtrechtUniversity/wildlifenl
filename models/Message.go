package models

type MessageRecord struct {
	ID             string  `json:"ID" format:"uuid" readOnly:"true" doc:"The ID for this message."`
	Name           string  `json:"name" minLength:"2" doc:"The name of this message."`
	Severity       int     `json:"severity" minimum:"1" maximum:"5" doc:"The severity for this message, where 1:debug 2:info 3:warning 4:urgent 5:critical."`
	Text           string  `json:"text" minLength:"5" doc:"The text of this message."`
	ExperimentID   string  `json:"experimentID,omitempty" format:"uuid" writeOnly:"true" required:"true" doc:"The ID of the experiment this message belongs to."`
	Trigger        string  `json:"trigger" enum:"encounter,answer,alarm,detection" doc:"The trigger type for this message."`
	SpeciesID      *string `json:"speciesID,omitempty" format:"uuid" writeOnly:"true" doc:"The optional ID of the species this message is associated with."`
	AnswerID       *string `json:"answerID,omitempty" format:"uuid" writeOnly:"true" doc:"The optional ID of the answer this message is associated with."`
	TriggerMeters  *int    `json:"triggerMeters,omitempty" minimum:"1" doc:"The distance in meters between location measurements of humans and the specified trigger to send this message. Only used if trigger = encounter or trigger = detection."`
	TriggerMinutes *int    `json:"triggerMinutes,omitempty" minimum:"1" doc:"Time window in minutes for encounter and detection messages. The human reading and the animal reading or detection end must fall within the window ending now, including both endpoints. The gap between readings must be shorter than the window for encounters. For detections, the gap to the detection interval may equal the window."`
}

type Message struct {
	MessageRecord
	Experiment Experiment `json:"experiment" doc:"The experiment that this message belongs to."`
	Species    *Species   `json:"species,omitempty" doc:"The optional species this message is associated with."`
	Answer     *Answer    `json:"answer,omitempty" doc:"The optional answer this message is associated with."`
	Activity   *int       `json:"activity,omitempty" doc:"The number of conveyances."`
}
