package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/entity"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/usecase"
)

type request struct {
	CEP string `json:"cep"`
}

type WeatherHandler struct {
	UseCase *usecase.GetWeatherByCEPUseCase
}

func NewWeatherHandler(useCase *usecase.GetWeatherByCEPUseCase) *WeatherHandler {
	return &WeatherHandler{UseCase: useCase}
}

func (h *WeatherHandler) Post(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusUnprocessableEntity, entity.ErrInvalidZipcode.Error())
		return
	}

	weather, err := h.UseCase.Execute(r.Context(), req.CEP)
	switch {
	case errors.Is(err, entity.ErrInvalidZipcode):
		respondError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, entity.ErrZipcodeNotFound):
		respondError(w, http.StatusNotFound, err.Error())
	case err != nil:
		log.Printf("get weather by cep %q: %v", req.CEP, err)
		respondError(w, http.StatusInternalServerError, "internal server error")
	default:
		respondJSON(w, http.StatusOK, weather)
	}
}

func respondJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"message": message})
}
