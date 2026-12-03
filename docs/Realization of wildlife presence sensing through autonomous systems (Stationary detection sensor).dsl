workspace WildlifeNL {

    model {
        animal = element Wild animal {
            tags animal
        }

        wildlifeSystem = softwareSystem WildlifeNL IFC {
            api = container API backend
        }
        
        animalSensingSystem = softwareSystem Animal sensing system {
            sensor = container Stationary detection sensor
            service = container Animal detection service
        }

        sensor - animal Detects
        sensor - service Submits information to
        service - api Communicates with
    }

    views {
        dynamic wildlifeSystem WildlifeSensing {
            title Wildlife presence sensing through autonomous systems (Stationary detection sensor)
            
            sensor - animal Detects animal
            sensor - service Submits detection
            service - api Submits detection metadata
           
            autolayout lr
        }
        
        styles {
            element Element {
                shape roundedbox
            }
            element Person {
                shape person
            }
            element animal {
                shape ellipse
            }
            element Boundary {
                strokeWidth 8
            }
            relationship Relationship {
                thickness 4
            }
        }
    }
}