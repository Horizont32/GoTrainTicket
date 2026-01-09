package models

type TrainInfo struct {
	TrainNumber            string
	OriginStationCode      string
	DestinationStationCode string
	LocalDepartureDateTime string
	CarType                CarType
	MinPrice               float64
	TotalPlaces            int
	LowerPlaces            *int
	UpperPlaces            *int
}

type CompartmentPlaces struct {
	CompartmentNumber string   `json:"compartment_number"`
	Places            []string `json:"places"`
}

type RzdTrainResponse struct {
	OriginStationCode      string  `json:"OriginStationCode"`
	DestinationStationCode string  `json:"DestinationStationCode"`
	Trains                 []Train `json:"Trains"`
}

type Train struct {
	TrainNumber string     `json:"TrainNumber"`
	CarGroups   []CarGroup `json:"CarGroups"`
}

type CarGroup struct {
	CarType            string  `json:"CarType"`
	CarTypeName        string  `json:"CarTypeName"`
	MinPrice           float64 `json:"MinPrice"`
	PlaceQuantity      int     `json:"PlaceQuantity"`
	TotalPlaceQuantity int     `json:"TotalPlaceQuantity"`
	LowerPlaceQuantity int     `json:"LowerPlaceQuantity"`
	UpperPlaceQuantity int     `json:"UpperPlaceQuantity"`
}
