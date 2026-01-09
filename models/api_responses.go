package models

type StationCodeResponse struct {
	Cities []CityResponse `json:"city"`
}

type CityResponse struct {
	Name          string `json:"name"`
	TransportType string `json:"transportType"`
	ExpressCode   string `json:"expressCode,omitempty"`
	Region        string
	CityId        string
}

type CarListResponse struct {
	Cars []CarResponse `json:"cars"`
}

type CarResponse struct {
	CarNumber                string
	CarPlaceNameEn           string
	CarTypeName              string
	FreePlaces               string
	FreePlacesByCompartments []FreePlacesByCompartmentResponse `json:",omitempty"`
}

type FreePlacesByCompartmentResponse struct {
	CompartmentNumber string
	Places            string
}
