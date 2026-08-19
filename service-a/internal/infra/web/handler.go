package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/entity"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
)

type request struct {
	CEP string `json:"cep"`
}

type CEPHandler struct {
	UseCase *usecase.ForwardCEPUseCase
}

func NewCEPHandler(useCase *usecase.ForwardCEPUseCase) *CEPHandler {
	return &CEPHandler{UseCase: useCase}
}

func (h *CEPHandler) Post(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusUnprocessableEntity, entity.ErrInvalidZipcode.Error())
		return
	}

	resp, err := h.UseCase.Execute(r.Context(), req.CEP)
	switch {
	case errors.Is(err, entity.ErrInvalidZipcode):
		respondError(w, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		log.Printf("forward cep %q: %v", req.CEP, err)
		respondError(w, http.StatusInternalServerError, "internal server error")
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(resp.Body)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": message})
}
