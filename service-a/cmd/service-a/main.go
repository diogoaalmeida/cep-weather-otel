package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	otelinfra "github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/otel"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/serviceb"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/infra/web"
	"github.com/diogoaalmeida/cep-weather-otel/service-a/internal/usecase"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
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

	ctx := context.Background()
	shutdownTracer, err := otelinfra.InitTracerProvider(ctx, "service-a")
	if err != nil {
		log.Fatalf("init tracer provider: %v", err)
	}
	defer shutdownTracer(ctx)

	useCase := usecase.NewForwardCEPUseCase(serviceb.NewClient(serviceBURL))
	handler := web.NewCEPHandler(useCase)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /cep", handler.Post)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("service-a listening on %s, forwarding to %s", addr, serviceBURL)
	log.Fatal(http.ListenAndServe(addr, otelhttp.NewHandler(mux, "service-a")))
}
