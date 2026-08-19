package usecase

import (
	"context"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/entity"
)

type WeatherResponse struct {
	StatusCode int
	Body       []byte
}

type ServiceBClient interface {
	GetWeather(ctx context.Context, cep string) (WeatherResponse, error)
}

type ForwardCEPUseCase struct {
	Client ServiceBClient
}

func NewForwardCEPUseCase(client ServiceBClient) *ForwardCEPUseCase {
	return &ForwardCEPUseCase{Client: client}
}

func (uc *ForwardCEPUseCase) Execute(ctx context.Context, cep string) (WeatherResponse, error) {
	if !entity.IsValidCEP(cep) {
		return WeatherResponse{}, entity.ErrInvalidZipcode
	}

	return uc.Client.GetWeather(ctx, cep)
}
