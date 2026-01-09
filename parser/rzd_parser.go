package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/horizont32/TicketAssistantBot/models"
)

type RZDParser struct {
	client      *http.Client
	baseUrl     string
	Origin      string
	Destination string
}

func NewRZDParser(originCity, destinationCity string) *RZDParser {
	return &RZDParser{
		client:      &http.Client{Timeout: 30 * time.Second},
		baseUrl:     "https://ticket.rzd.ru/",
		Origin:      originCity,
		Destination: destinationCity,
	}
}

func (p *RZDParser) setHeadersForRequest(req *http.Request) {
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Cookie", "session-cookie=18166d5b49766c47a259a5056940ac724c2d050b0a710ca34e56b3af68f559c0a12529d3e56a27a43e02ce45d5c6b3b5; accessible=false; _ym_uid=173569494676740446; _ym_d=1735694946; _ym_visorc=b; _ym_isad=2; LANG_SITE=ru; oxxfgh=a03509c5-5009-44bb-9d79-14803daf25b4%230%2386400000%235000%231800000%2322900; uwyii=bb6be069-c6f5-c470-7381-758cb29e933a; uwyiert=a023ea35-4969-0cb2-e954-f83970ced221; JSESSIONID=DBC4D6F40C0E6207CB9FF4B8C55309C6")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Referer", "https://ticket.rzd.ru/searchresults/v/1/5a13bbe4340c745ca1e83994/5a323c29340c7441a0a556bb/2025-01-06")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("bs", "a03509c5-5009-44bb-9d79-14803daf25b4")
	req.Header.Set("sec-ch-ua", `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`)
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
}

func (p *RZDParser) GetTrains(origin, destination int, departureDate time.Time) (*models.RzdTrainResponse, error) {
	dateStr := departureDate.Format("2006-01-02T00:00:00")
	url := p.baseUrl + "api/v1/railway-service/prices/train-pricing"

	r, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	p.setHeadersForRequest(r)

	q := r.URL.Query()
	q.Add("service_provider", "B2B_RZD")
	q.Add("origin", strconv.Itoa(origin))
	q.Add("destination", strconv.Itoa(destination))
	q.Add("departureDate", dateStr)
	q.Add("carGrouping", "DontGroup")
	q.Add("getByLocalTime", "true")
	q.Add("specialPlacesDemand", "StandardPlacesAndForDisabledPersons")
	q.Add("carIssuingType", "Passenger")
	q.Add("getTrainsFromSchedule", "true")
	r.URL.RawQuery = q.Encode()

	result, err := p.client.Do(r)
	if err != nil {
		return nil, fmt.Errorf("error getting train info")
	}

	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, fmt.Errorf("error getting train info")
	}

	var trainApiResponse models.RzdTrainResponse
	err = json.Unmarshal(body, &trainApiResponse)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling train info")
	}

	return &trainApiResponse, nil
}

func (p *RZDParser) GetStationCodeByCityName(city string) (int, error) {
	url := p.baseUrl + "api/v1/suggests"
	r, err := http.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		log.Fatal(err)
		return 0, err
	}
	p.setHeadersForRequest(r)

	q := r.URL.Query()
	q.Add("Query", city)
	q.Add("TransportType", "rail,bus")
	q.Add("GroupResults", "true")
	q.Add("RailwaySortPriority", "true")
	q.Add("SynonymOn", "1")
	r.URL.RawQuery = q.Encode()

	result, err := p.client.Do(r)
	if err != nil {
		return 0, fmt.Errorf("error getting station code")
	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		return 0, fmt.Errorf("error reading station code from stream")
	}

	var stationCodeResponse models.StationCodeResponse
	err = json.Unmarshal(body, &stationCodeResponse)
	if err != nil {
		return 0, fmt.Errorf("error unmarshalling station code from stream")
	}

	if len(stationCodeResponse.Cities) == 0 {
		return 0, fmt.Errorf("error getting station code from stream")
	}

	return strconv.Atoi(stationCodeResponse.Cities[0].ExpressCode)
}

func (p *RZDParser) FilterByTrain(resp *models.RzdTrainResponse, trainNumber string) (*models.Train, error) {
	for _, train := range resp.Trains {
		if train.TrainNumber == trainNumber {
			return &train, nil
		}
	}

	return nil, fmt.Errorf("train not found")
}

func (p *RZDParser) FilterByCarType(resp *models.Train, carType models.CarType) (*models.CarGroup, error) {

	//cars := make([]*models.Car, 0, 1)

	for _, car := range resp.CarGroups {
		parsedCarType, ok := models.ParseCarType(car.CarTypeName)
		if !ok {
			return nil, fmt.Errorf("invalid car type")
		}

		if parsedCarType == carType {
			return &car, nil
		}
	}

	return nil, fmt.Errorf("car type not found")
}

func (p *RZDParser) GetAllCars(trainInfo *models.TrainInfo) (*models.CarListResponse, error) {

	url := p.baseUrl + "apib2b/p/Railway/V1/Search/CarPricing"

	payload := models.NewCarPricingRequestPayload(trainInfo)

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		fmt.Errorf("error marshalling car pricing payload")
		return nil, err
	}

	r, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonPayload))

	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	p.setHeadersForRequest(r)
	r.Header.Set("Content-Type", "application/json")

	q := r.URL.Query()
	q.Add("service_Provider", "B2B_RZD")
	q.Add("isBonusPurchase", "false")
	r.URL.RawQuery = q.Encode()

	result, err := p.client.Do(r)
	if err != nil {
		return nil, fmt.Errorf("error getting car places")
	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading car places")
	}

	log.Println(string(body))

	var carList models.CarListResponse
	if json.Unmarshal(body, &carList) != nil {
		return nil, fmt.Errorf("error unmarshalling car places")
	}

	return &carList, nil
}

func (p *RZDParser) FilterCarsByCarType(carsApiData *models.CarListResponse, desiredCarType models.CarType) ([]models.CarResponse, error) {

	cars := make([]models.CarResponse, 0)

	for _, car := range carsApiData.Cars {
		parsedCarType, ok := models.ParseCarType(car.CarTypeName)

		if !ok {
			return nil, fmt.Errorf("invalid car type")
		}

		if parsedCarType == desiredCarType {
			cars = append(cars, car)
		}
	}

	if len(cars) == 0 {
		return nil, fmt.Errorf("cars not found")
	}

	return cars, nil
}
