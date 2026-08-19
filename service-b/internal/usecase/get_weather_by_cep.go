package usecase

import (
	"context"

	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/entity"
	"go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("github.com/diogoaalmeida/cep-weather-otel/service-b/internal/usecase")

type Location struct {
	City string
}

type LocationFinder interface {
	Find(ctx context.Context, cep string) (Location, error)
}

type WeatherFinder interface {
	FindByCity(ctx context.Context, city string) (tempC float64, err error)
}

type GetWeatherByCEPUseCase struct {
	LocationFinder LocationFinder
	WeatherFinder  WeatherFinder
}

func NewGetWeatherByCEPUseCase(locationFinder LocationFinder, weatherFinder WeatherFinder) *GetWeatherByCEPUseCase {
	return &GetWeatherByCEPUseCase{
		LocationFinder: locationFinder,
		WeatherFinder:  weatherFinder,
	}
}

func (uc *GetWeatherByCEPUseCase) Execute(ctx context.Context, cep string) (entity.Weather, error) {
	if !entity.IsValidCEP(cep) {
		return entity.Weather{}, entity.ErrInvalidZipcode
	}

	locationCtx, locationSpan := tracer.Start(ctx, "cep-lookup")
	location, err := uc.LocationFinder.Find(locationCtx, cep)
	locationSpan.End()
	if err != nil {
		return entity.Weather{}, err
	}

	weatherCtx, weatherSpan := tracer.Start(ctx, "weather-lookup")
	tempC, err := uc.WeatherFinder.FindByCity(weatherCtx, location.City)
	weatherSpan.End()
	if err != nil {
		return entity.Weather{}, err
	}

	return entity.NewWeather(location.City, tempC), nil
}
