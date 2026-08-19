package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	otelinfra "github.com/diogoaalmeida/cep-weather-otel/service-b/internal/infra/otel"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/infra/viacep"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/infra/weatherapi"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/infra/web"
	"github.com/diogoaalmeida/cep-weather-otel/service-b/internal/usecase"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	godotenv.Load()

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		log.Fatal("WEATHER_API_KEY is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	ctx := context.Background()
	shutdownTracer, err := otelinfra.InitTracerProvider(ctx, "service-b")
	if err != nil {
		log.Fatalf("init tracer provider: %v", err)
	}
	defer shutdownTracer(ctx)

	useCase := usecase.NewGetWeatherByCEPUseCase(viacep.NewClient(), weatherapi.NewClient(apiKey))
	handler := web.NewWeatherHandler(useCase)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /weather", handler.Post)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("service-b listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, otelhttp.NewHandler(mux, "service-b")))
}
