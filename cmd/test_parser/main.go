package main

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/horizont32/TicketAssistantBot/common"
	"github.com/horizont32/TicketAssistantBot/models"
)
import "github.com/horizont32/TicketAssistantBot/parser"

func main() {
	fmt.Println("Парсер запускается...")
	p := parser.NewRZDParser("Брянск", "Москва")
	originStationCode, err := p.GetStationCodeByCityName(p.Origin)
	if err != nil {
		fmt.Println(err)
	}
	destinationStationCode, err := p.GetStationCodeByCityName(p.Destination)
	if err != nil {
		fmt.Println(err)
	}
	departureTime := time.Date(2026, 01, 12, 0, 0, 0, 0, time.UTC)
	departureTimeStr := departureTime.Format("2006-01-02T00:00:00")
	res, err := p.GetTrains(originStationCode, destinationStationCode, departureTime)

	if err != nil {
		fmt.Println(err, res)
	}

	actualTrainData, err := p.FilterByTrain(res, "742В")
	if err != nil {
		fmt.Println(err, actualTrainData)
	}

	actualCarGroupData, err := p.FilterByCarType(actualTrainData, models.CarTypeKupe)
	if err != nil {
		fmt.Println(err, actualCarGroupData)
	}

	common.PrettyPrint(actualCarGroupData)
	trainInfo := models.TrainInfo{
		TrainNumber:            actualTrainData.TrainNumber,
		OriginStationCode:      strconv.Itoa(originStationCode),
		DestinationStationCode: strconv.Itoa(destinationStationCode),
		LocalDepartureDateTime: departureTimeStr,
		CarType:                models.CarTypeKupe,
	}
	log.Println(departureTimeStr)

	cars, err := p.GetAllCars(&trainInfo)
	if err != nil {
		fmt.Println(err)
	}

	targetCars, err := p.FilterCarsByCarType(cars, models.CarTypeKupe)
	if err != nil {
		fmt.Println(err, targetCars)
	}

	common.PrettyPrint(targetCars)
	placesInCar, err := models.GetCarPlacesData(targetCars)
	if err != nil {
		fmt.Println(err)
	}

	common.PrettyPrint(placesInCar)
}
