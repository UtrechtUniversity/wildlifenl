workspace "WildlifeNL" {

    model {
        landuser = person "Land user"
        researcher = person "Researcher"
        manager = person "Wildlife Manager"

        wildlifeSystem = softwareSystem "WildlifeNL IFC" {
            wildrapport = container "WildGids"
            api = container "API backend"
            wildresearch = container "WildResearch"
            wildmanager = container "WildManager"
        }

        landuser -> wildrapport "Uses"
        wildrapport -> api "Communicates with"
        api -> wildrapport "Returns information to"
        researcher -> wildresearch "Uses"
        wildresearch -> api "Communicates with"
        api -> wildresearch "Returns information to"
        manager -> wildmanager "Uses"
        wildmanager -> api "Communicates with"
        api -> wildmanager "Returns information to"
    }

    views {
        dynamic wildlifeSystem "ReportDamageInteraction" {
            title "Interaction-driven experiential data collection (wildlife-inflicted damage)"

            researcher -> wildresearch "Creates experiment with questionnaire"
            wildresearch -> api "Adds experiment and questionnaire"
            landuser -> wildrapport "Reports an wildlife-inflicted damage interaction"
            wildrapport -> api "Submits the damage report"
            api -> wildrapport "Returns a questionnaire"
            landuser -> wildrapport "Completes the questionnaire"
            wildrapport -> api "Submits questionnaire responses"
            api -> wildrapport "Returns advisory messages based on questionnaire response"
            wildrapport -> landuser "Receives advisory push message"
            researcher -> wildresearch "Acquires experiment data and questionnaire responses"
            wildresearch -> api "Get experiment data and questionnaire responses"
            manager -> wildmanager "Acquires submitted wildlife-inflicted damage interactions"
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