package entity_test

import (
	"testing"

	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/entity"
	"github.com/stretchr/testify/assert"
)

func TestGivenCelsiusTemperature_WhenNewWeather_ThenShouldConvertToFahrenheitAndKelvin(t *testing.T) {
	weather := entity.NewWeather("Sao Paulo", 28.5)

	assert.Equal(t, entity.Weather{City: "Sao Paulo", TempC: 28.5, TempF: 83.3, TempK: 301.65}, weather)
}

func TestGivenNegativeCelsiusTemperature_WhenNewWeather_ThenShouldConvertCorrectly(t *testing.T) {
	weather := entity.NewWeather("Curitiba", -10)

	assert.Equal(t, entity.Weather{City: "Curitiba", TempC: -10, TempF: 14, TempK: 263.15}, weather)
}
