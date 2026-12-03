workspace "WildlifeNL" {

    model {
        recreationist = person "Recreationist"
        researcher = person "Researcher"
        animal = element "Wild animal" {
            tags "animal"
        }

        wildlifeSystem = softwareSystem "WildlifeNL IFC" {
            wildgids = container "WildGids"
            api = container "API backend"
            wildresearch = container "WildResearch"
        }
        
        animalSensingSystem = softwareSystem "Animal sensing system" {
            bornesensor = container "Animal-borne sensor"
            locationservice = container "Animal location service"
        }

        wildgids -> recreationist "Informs"
        wildgids -> api "Communicates with"
        api -> wildgids "Returns information to"
        researcher -> wildresearch "Uses"
        wildresearch -> api "Communicates with"
        api -> wildresearch "Returns information to"
        animal -> bornesensor "Inputs data" 
        wildgids -> bornesensor "Detects"
    }

    views {
        dynamic wildlifeSystem "EncounterIntervention" {
            title "Encounter-driven proactive intervention (Bluetooth contact-tracing)"
            
            researcher -> wildresearch "Creates experiment with push message triggered on Encounter"
            wildresearch -> api "Adds experiment and push message"
            animal -> bornesensor "Provides location"
            wildgids -> bornesensor "Detects using Bluetooth"
            wildgids -> api "Submits location and detected sensorID"
            api -> wildgids "Returns advisory push message based on Encounter"
            wildgids -> recreationist "Receives advisory push message"
            researcher -> wildresearch "Acquires experiment data and questionnaire responses"
            wildresearch -> api "Get experiment data and questionnaire responses"
            
            autolayout lr
        }
        
        styles {
            element "Element" {
                shape roundedbox
            }
            element "Person" {
                shape person
            }
            element "animal" {
                shape ellipse
            }
            element "Boundary" {
                strokeWidth 8
            }
            relationship "Relationship" {
                thickness 4
            }
        }
    }
}