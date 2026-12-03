workspace "WildlifeNL" {

    model {
        recreationist = person "Recreationist"
        researcher = person "Researcher"
        manager = person "Nature Area Manager"

        wildlifeSystem = softwareSystem "WildlifeNL IFC" {
            wildgids = container "WildGids"
            api = container "API backend"
            wildresearch = container "WildResearch"
            wildmanager = container "WildManager"
        }

        recreationist -> wildgids "Uses"
        wildgids -> api "Communicates with"
        api -> wildgids "Returns information to"
        researcher -> wildresearch "Uses"
        wildresearch -> api "Communicates with"
        api -> wildresearch "Returns information to"
        manager -> wildmanager "Uses"
        wildmanager -> api "Communicates with"
        api -> wildmanager "Returns information to"
    }

    views {
        dynamic wildlifeSystem "ReportSightingInteraction" {
            title "Interaction-driven experiential data collection (wildlife sighting)"

            researcher -> wildresearch "Creates experiment with questionnaire"
            wildresearch -> api "Adds experiment and questionnaire"
            recreationist -> wildgids "Reports a wildlife sighting interaction"
            wildgids -> api "Submits the sighting"
            api -> wildgids "Returns a questionnaire"
            recreationist -> wildgids "Completes the questionnaire"
            wildgids -> api "Submits questionnaire responses"
            api -> wildgids "Returns advisory messages based on questionnaire responses"
            wildgids -> recreationist "Receives advisory push message"
            researcher -> wildresearch "Acquires experiment data and questionnaire responses"
            wildresearch -> api "Get experiment data and questionnaire responses"
            manager -> wildmanager "Acquires submitted interactions for living lab"
            wildmanager -> api "Get submitted interactions data"
            
            autolayout lr
        }
        
        styles {
            element "Element" {
                shape roundedbox
            }
            element "Person" {
                shape person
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