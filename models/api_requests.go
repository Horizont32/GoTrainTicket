package models

type CarPricingRequest struct {
	OriginCode              string `json:"OriginCode"`
	DestinationCode         string `json:"DestinationCode"`
	Provider                string `json:"Provider"`
	DepartureDate           string `json:"DepartureDate"`
	TrainNumber             string `json:"TrainNumber"`
	SpecialPlacesDemand     string `json:"SpecialPlacesDemand"`
	OnlyFpkBranded          bool   `json:"OnlyFpkBranded"`
	HasPlacesForLargeFamily bool   `json:"HasPlacesForLargeFamily"`
	CarIssuingType          string `json:"CarIssuingType"`
}

func NewCarPricingRequestPayload(trainInfo *TrainInfo) *CarPricingRequest {
	return &CarPricingRequest{
		OriginCode:              trainInfo.OriginStationCode,
		DestinationCode:         trainInfo.DestinationStationCode,
		Provider:                "P1",
		DepartureDate:           trainInfo.LocalDepartureDateTime,
		TrainNumber:             trainInfo.TrainNumber,
		SpecialPlacesDemand:     "StandardPlacesAndForDisabledPersons",
		OnlyFpkBranded:          false,
		HasPlacesForLargeFamily: false,
		CarIssuingType:          "All",
	}
}
