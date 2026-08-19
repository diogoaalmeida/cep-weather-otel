package serviceb_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/serviceb"
	"github.com/stretchr/testify/assert"
)

func TestGivenCEP_WhenGetWeather_ThenShouldForwardAndRelayResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/weather", r.URL.Path)

		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"cep":"01310100"}`, string(body))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"city":"Sao Paulo","temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`))
	}))
	defer server.Close()

	client := serviceb.NewClient(server.URL)
	resp, err := client.GetWeather(context.Background(), "01310100")

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.JSONEq(t, `{"city":"Sao Paulo","temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`, string(resp.Body))
}

func TestGivenServiceBReturnsError_WhenGetWeather_ThenShouldRelayStatusAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"can not find zipcode"}`))
	}))
	defer server.Close()

	client := serviceb.NewClient(server.URL)
	resp, err := client.GetWeather(context.Background(), "00000000")

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.JSONEq(t, `{"message":"can not find zipcode"}`, string(resp.Body))
}
