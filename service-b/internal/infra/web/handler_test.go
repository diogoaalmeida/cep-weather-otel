package web_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/entity"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/infra/web"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/usecase"
	"github.com/stretchr/testify/assert"
)

type locationFinderStub struct {
	location usecase.Location
	err      error
}

func (s *locationFinderStub) Find(_ context.Context, _ string) (usecase.Location, error) {
	return s.location, s.err
}

type weatherFinderStub struct {
	tempC float64
	err   error
}

func (s *weatherFinderStub) FindByCity(_ context.Context, _ string) (float64, error) {
	return s.tempC, s.err
}

func newTestHandler(locationErr, weatherErr error, tempC float64) *web.WeatherHandler {
	uc := usecase.NewGetWeatherByCEPUseCase(
		&locationFinderStub{location: usecase.Location{City: "Sao Paulo"}, err: locationErr},
		&weatherFinderStub{tempC: tempC, err: weatherErr},
	)
	return web.NewWeatherHandler(uc)
}

func doRequest(t *testing.T, handler *web.WeatherHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/weather", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.Post(rec, req)
	return rec
}

func TestGivenValidCEP_WhenPost_ThenShouldReturn200WithCityAndTemperatures(t *testing.T) {
	handler := newTestHandler(nil, nil, 28.5)

	rec := doRequest(t, handler, `{"cep":"01310100"}`)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body entity.Weather
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, entity.Weather{City: "Sao Paulo", TempC: 28.5, TempF: 83.3, TempK: 301.65}, body)
}

func TestGivenMalformedCEP_WhenPost_ThenShouldReturn422(t *testing.T) {
	handler := newTestHandler(nil, nil, 28.5)

	rec := doRequest(t, handler, `{"cep":"123"}`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{"message":"invalid zipcode"}`, rec.Body.String())
}

func TestGivenUnknownCEP_WhenPost_ThenShouldReturn404(t *testing.T) {
	handler := newTestHandler(entity.ErrZipcodeNotFound, nil, 0)

	rec := doRequest(t, handler, `{"cep":"00000000"}`)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"can not find zipcode"}`, rec.Body.String())
}

func TestGivenMalformedJSONBody_WhenPost_ThenShouldReturn422(t *testing.T) {
	handler := newTestHandler(nil, nil, 28.5)

	rec := doRequest(t, handler, `not-json`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{"message":"invalid zipcode"}`, rec.Body.String())
}
