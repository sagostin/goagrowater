package irrigation

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type OpenMeteoClient struct {
	BaseURL string
	Client  *http.Client
}

type WeatherResult struct {
	Latitude   float64    `json:"latitude"`
	Longitude  float64    `json:"longitude"`
	Daily      DailyData  `json:"daily"`
	DailyUnits DailyUnits `json:"daily_units"`
}

type DailyData struct {
	Time             []string  `json:"time"`
	ET0              []float64 `json:"et0_fao"`
	Rainfall         []float64 `json:"precipitation_sum"`
	TemperatureMax   []float64 `json:"temperature_2m_max"`
	TemperatureMin   []float64 `json:"temperature_2m_min"`
	RelativeHumidity []float64 `json:"relative_humidity_2m_mean"`
	WindSpeed        []float64 `json:"wind_speed_10m_max"`
}

type DailyUnits struct {
	Time           string `json:"time"`
	ET0            string `json:"et0_fao"`
	Rainfall       string `json:"precipitation_sum"`
	TemperatureMax string `json:"temperature_2m_max"`
	TemperatureMin string `json:"temperature_2m_min"`
}

func NewOpenMeteoClient() *OpenMeteoClient {
	return &OpenMeteoClient{
		BaseURL: "https://api.open-meteo.com/v1/forecast",
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *OpenMeteoClient) FetchWeather(lat, lng float64, startDate, endDate string) (*WeatherResult, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.4f", lat))
	params.Set("longitude", fmt.Sprintf("%.4f", lng))
	params.Set("daily", "et0_fao,precipitation_sum,temperature_2m_max,temperature_2m_min,relative_humidity_2m_mean,wind_speed_10m_max")
	params.Set("start_date", startDate)
	params.Set("end_date", endDate)
	params.Set("timezone", "auto")

	resp, err := c.Client.Get(c.BaseURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("weather API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather API error %d: %s", resp.StatusCode, string(body))
	}

	var result WeatherResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("weather API decode failed: %w", err)
	}
	return &result, nil
}

type ClimateData struct {
	Latitude         float64
	AltitudeM        float64
	FrostDays        int
	AnnualRainfallMm float64
	AnnualET0Mm      float64
	AridityIndex     float64
	HardinessZone    string
}

func ComputeClimateData(weather *WeatherResult) ClimateData {
	var totalRainfall, totalET0, frostDays int
	minTemps := weather.Daily.TemperatureMin

	for i := range weather.Daily.Time {
		totalRainfall += int(weather.Daily.Rainfall[i])
		totalET0 += int(weather.Daily.ET0[i])
		if minTemps[i] <= 0 {
			frostDays++
		}
	}

	aridity := 0.0
	if totalET0 > 0 {
		aridity = float64(totalRainfall) / float64(totalET0)
	}

	cd := ClimateData{
		Latitude:         weather.Latitude,
		AnnualRainfallMm: float64(totalRainfall),
		AnnualET0Mm:      float64(totalET0),
		FrostDays:        frostDays,
		AridityIndex:     aridity,
	}

	cd.HardinessZone = classifyHardinessZone(weather.Latitude, minTemps)
	return cd
}

func classifyHardinessZone(lat float64, minTemps []float64) string {
	avgAnnualMin := 0.0
	if len(minTemps) > 0 {
		sum := 0.0
		for _, t := range minTemps {
			sum += t
		}
		avgAnnualMin = sum / float64(len(minTemps))
	}

	if lat >= 49 && lat <= 52 {
		if avgAnnualMin > -10 {
			return "7b"
		} else if avgAnnualMin > -18 {
			return "7a"
		} else if avgAnnualMin > -23 {
			return "6b"
		}
		return "6a"
	} else if lat >= 45 && lat < 49 {
		if avgAnnualMin > -10 {
			return "8a"
		} else if avgAnnualMin > -18 {
			return "7b"
		}
		return "7a"
	}

	if avgAnnualMin > -5 {
		return "9"
	} else if avgAnnualMin > -12 {
		return "8"
	} else if avgAnnualMin > -18 {
		return "7"
	} else if avgAnnualMin > -23 {
		return "6"
	}
	return "5"
}

type WaterBudgetInput struct {
	Latitude          float64
	Longitude         float64
	StartDate         string
	EndDate           string
	Crop              CropProfile
	AvailableWaterMmM float64
	IrrigationMode    string
}

type WaterBudgetOutput struct {
	Daily                []DailyBalance
	Monthly              []MonthlyBalance
	SeasonalIrrigationMm float64
	TotalRainfallMm      float64
	TotalETcMm           float64
	IrrigationEfficiency float64
}

type DailyBalance struct {
	Date          string
	RainfallMm    float64
	ET0Mm         float64
	IrrigationMm  float64
	DeficitMm     float64
	ExcessMm      float64
	SoilStorageMm float64
}

type MonthlyBalance struct {
	Month        string
	RainfallMm   float64
	ETcMm        float64
	IrrigationMm float64
	DeficitMm    float64
}

func ComputeWaterBudgetWeather(lat, lng float64, input WaterBudgetInput) (*WaterBudgetOutput, error) {
	client := NewOpenMeteoClient()
	weather, err := client.FetchWeather(lat, lng, input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}

	out := &WaterBudgetOutput{
		IrrigationEfficiency: 0.9,
	}
	soilStorage := input.AvailableWaterMmM * 0.6

	for i := range weather.Daily.Time {
		et0 := weather.Daily.ET0[i]
		kc := 0.9
		etc := et0 * kc
		rain := weather.Daily.Rainfall[i]
		effectiveRain := rain * 0.75
		irrigNeed := etc - effectiveRain
		if irrigNeed < 0 {
			irrigNeed = 0
			soilStorage += -irrigNeed
			if soilStorage > input.AvailableWaterMmM {
				soilStorage = input.AvailableWaterMmM
			}
		}
		deficit := etc - effectiveRain - irrigNeed
		excess := 0.0
		if deficit < 0 {
			excess = -deficit
			deficit = 0
		}

		out.Daily = append(out.Daily, DailyBalance{
			Date:          weather.Daily.Time[i],
			RainfallMm:    rain,
			ET0Mm:         etc,
			IrrigationMm:  irrigNeed,
			DeficitMm:     deficit,
			ExcessMm:      excess,
			SoilStorageMm: soilStorage,
		})
		out.TotalRainfallMm += rain
		out.TotalETcMm += etc
		out.SeasonalIrrigationMm += irrigNeed
	}

	return out, nil
}

func ComputeSeasonalWaterDemand(crop CropProfile, areaSqM float64, efficiency float64) float64 {
	areaHa := areaSqM / 10000
	demand := crop.WaterRequirementMmSeason * areaHa * 10000 / 1000
	return demand / efficiency
}

func GetWaterBudgetDemo(lat, lng float64) ([]DailyBalance, error) {
	return []DailyBalance{
		{Date: "2024-01-01", RainfallMm: 25, ET0Mm: 1.2, IrrigationMm: 0, DeficitMm: 0, ExcessMm: 10, SoilStorageMm: 15},
		{Date: "2024-01-02", RainfallMm: 10, ET0Mm: 1.5, IrrigationMm: 2, DeficitMm: 0, ExcessMm: 0, SoilStorageMm: 17},
		{Date: "2024-01-03", RainfallMm: 5, ET0Mm: 2.0, IrrigationMm: 5, DeficitMm: 0, ExcessMm: 0, SoilStorageMm: 20},
	}, nil
}
