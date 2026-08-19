package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/serviceb"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/web"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	serviceBURL := os.Getenv("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	useCase := usecase.NewForwardCEPUseCase(serviceb.NewClient(serviceBURL))
	handler := web.NewCEPHandler(useCase)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /cep", handler.Post)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("service-a listening on %s, forwarding to %s", addr, serviceBURL)
	log.Fatal(http.ListenAndServe(addr, mux))
}
