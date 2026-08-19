package serviceb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout:   5 * time.Second,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}
}

type requestBody struct {
	CEP string `json:"cep"`
}

func (c *Client) GetWeather(ctx context.Context, cep string) (usecase.WeatherResponse, error) {
	payload, err := json.Marshal(requestBody{CEP: cep})
	if err != nil {
		return usecase.WeatherResponse{}, err
	}

	endpoint := fmt.Sprintf("%s/weather", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return usecase.WeatherResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return usecase.WeatherResponse{}, err
	}
	defer resp.Body.Close()
	log.Printf("service-b: cep=%s status=%d duration=%s", cep, resp.StatusCode, time.Since(start))

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return usecase.WeatherResponse{}, err
	}

	return usecase.WeatherResponse{StatusCode: resp.StatusCode, Body: body}, nil
}
