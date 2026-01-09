package models

import (
	"fmt"
	"strings"
)

type CarType string

const (
	CarTypeSV    CarType = "СВ"
	CarTypeKupe  CarType = "КУПЕ"
	CarTypeSit   CarType = "СИД"
	CarTypePlatz CarType = "ПЛАЦКАРТ"
)

func (carType CarType) HasCompartments() bool {
	switch carType {
	case CarTypeSV, CarTypeKupe, CarTypePlatz:
		return true
	}
	return false
}

func (carType CarType) isValid() bool {
	switch carType {
	case CarTypeSV, CarTypeKupe, CarTypePlatz, CarTypeSit:
		return true
	}
	return false
}

type CarData struct {
	CarNumber            string
	Places               []string
	PlacesByCompartments map[string][]string
}

func ParseCarType(s string) (CarType, bool) {
	ct := CarType(s)
	return ct, ct.isValid()
}

func ParseFreePlaces(s string) []string {
	if s == "" {
		return []string{}
	}
	sepPlaces := strings.Split(s, ",")

	res := make([]string, 0, len(sepPlaces))

	for _, placeStr := range sepPlaces {
		placeStr = strings.TrimSpace(placeStr)

		if placeStr == "" {
			continue
		}

		i := 0
		for i < len(placeStr) {
			if placeStr[i] < '0' || placeStr[i] > '9' {
				break
			}
			i++
		}

		if i > 0 {
			res = append(res, placeStr[:i])
		}

	}

	return res
}

func GetCarPlacesData(cars []CarResponse) (map[string]*CarData, error) {
	placesInCar := make(map[string]*CarData, len(cars))
	fmt.Printf("BUUU %v, %T \n", placesInCar, placesInCar)

	for _, targetCar := range cars {
		carData := placesInCar[targetCar.CarNumber]
		fmt.Printf("%p \n", carData)

		if carData == nil {
			carData = &CarData{CarNumber: targetCar.CarNumber}
			placesInCar[targetCar.CarNumber] = carData
		}

		fmt.Printf("%p \n", carData)
		carData.Places = append(carData.Places, ParseFreePlaces(targetCar.FreePlaces)...)

		carType, ok := ParseCarType(targetCar.CarTypeName)
		if !ok {
			fmt.Println("Нет такого вагона ващета")
			return nil, fmt.Errorf("no such CarType")
		}

		if carType.HasCompartments() && len(carData.Places) > 0 {

			if carData.PlacesByCompartments == nil {
				carData.PlacesByCompartments = make(map[string][]string)
			}

			for _, compartData := range targetCar.FreePlacesByCompartments {
				places := ParseFreePlaces(compartData.Places)
				carData.PlacesByCompartments[compartData.CompartmentNumber] = append(carData.PlacesByCompartments[compartData.CompartmentNumber], places...)
			}
		}
	}
	return placesInCar, nil
}
