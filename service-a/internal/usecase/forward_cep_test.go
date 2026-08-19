package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/entity"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
	"github.com/stretchr/testify/assert"
)

type serviceBClientStub struct {
	response usecase.WeatherResponse
	err      error
}

func (s *serviceBClientStub) GetWeather(_ context.Context, _ string) (usecase.WeatherResponse, error) {
	return s.response, s.err
}

func TestGivenValidCEP_WhenExecute_ThenShouldForwardToServiceB(t *testing.T) {
	want := usecase.WeatherResponse{StatusCode: 200, Body: []byte(`{"city":"Sao Paulo","temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`)}
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{response: want})

	got, err := uc.Execute(context.Background(), "01310100")

	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestGivenMalformedCEP_WhenExecute_ThenShouldReturnInvalidZipcodeWithoutCallingServiceB(t *testing.T) {
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{err: errors.New("should not be called")})

	_, err := uc.Execute(context.Background(), "123")

	assert.ErrorIs(t, err, entity.ErrInvalidZipcode)
}

func TestGivenServiceBUnreachable_WhenExecute_ThenShouldPropagateError(t *testing.T) {
	clientErr := errors.New("service-b unreachable")
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{err: clientErr})

	_, err := uc.Execute(context.Background(), "01310100")

	assert.ErrorIs(t, err, clientErr)
}
