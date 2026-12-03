workspace "WildlifeNL" {

    model {
        animal = element "Wild animal" {
            tags "animal"
        }

        wildlifeSystem = softwareSystem "WildlifeNL IFC" {
            api = container "API backend"
        }
        
        animalSensingSystem = softwareSystem "Animal sensing system" {
            bornesensor = container "Animal-borne sensor"
            locationservice = container "Animal location service"
        }

        animal -> bornesensor "Provides information to"
        bornesensor -> locationservice "Submits information to"
        locationservice -> api "Communicates with"
    }

    views {
        dynamic wildlifeSystem "WildlifeSensing" {
            title "Wildlife presence sensing through autonomous systems (Animal-borne sensor)"
            
            animal -> bornesensor "Provides location"
            bornesensor -> locationservice "Submits location"
            locationservice -> api "Submits location"
           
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