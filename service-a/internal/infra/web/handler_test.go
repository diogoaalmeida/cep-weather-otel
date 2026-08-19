package web_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/web"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
	"github.com/stretchr/testify/assert"
)

var errServiceBNotCalled = errors.New("service-b should not be called")

type serviceBClientStub struct {
	response usecase.WeatherResponse
	err      error
}

func (s *serviceBClientStub) GetWeather(_ context.Context, _ string) (usecase.WeatherResponse, error) {
	return s.response, s.err
}

func doRequest(t *testing.T, handler *web.CEPHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/cep", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.Post(rec, req)
	return rec
}

func TestGivenValidCEP_WhenPost_ThenShouldRelayServiceBResponse(t *testing.T) {
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{
		response: usecase.WeatherResponse{
			StatusCode: http.StatusOK,
			Body:       []byte(`{"city":"Sao Paulo","temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`),
		},
	})
	handler := web.NewCEPHandler(uc)

	rec := doRequest(t, handler, `{"cep":"01310100"}`)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"city":"Sao Paulo","temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`, rec.Body.String())
}

func TestGivenMalformedCEP_WhenPost_ThenShouldReturn422WithoutCallingServiceB(t *testing.T) {
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{err: errServiceBNotCalled})
	handler := web.NewCEPHandler(uc)

	rec := doRequest(t, handler, `{"cep":"123"}`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{"message":"invalid zipcode"}`, rec.Body.String())
}

func TestGivenNonStringCEP_WhenPost_ThenShouldReturn422(t *testing.T) {
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{err: errServiceBNotCalled})
	handler := web.NewCEPHandler(uc)

	rec := doRequest(t, handler, `{"cep":29902555}`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{"message":"invalid zipcode"}`, rec.Body.String())
}

func TestGivenUnknownCEP_WhenPost_ThenShouldRelay404FromServiceB(t *testing.T) {
	uc := usecase.NewForwardCEPUseCase(&serviceBClientStub{
		response: usecase.WeatherResponse{
			StatusCode: http.StatusNotFound,
			Body:       []byte(`{"message":"can not find zipcode"}`),
		},
	})
	handler := web.NewCEPHandler(uc)

	rec := doRequest(t, handler, `{"cep":"00000000"}`)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"can not find zipcode"}`, rec.Body.String())
}
