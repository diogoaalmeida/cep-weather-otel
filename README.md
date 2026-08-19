# cep-weather-otel

Two microservices that resolve a Brazilian CEP to a city and its current temperature, with distributed tracing across both services via OpenTelemetry and Zipkin.

- **service-a** (input): validates the CEP and forwards the request to service-b.
- **service-b** (orchestration): resolves the CEP to a city (ViaCEP), looks up the current temperature (WeatherAPI), and returns it converted to Celsius, Fahrenheit, and Kelvin.

## Run

Copy `.env.example` to `.env` and set a [WeatherAPI](https://www.weatherapi.com/) key:

```bash
cp .env.example .env
# edit .env, set WEATHER_API_KEY
```

```bash
docker compose up --build
```

This starts service-a (`:8080`), service-b, an OTEL Collector, and Zipkin (`:9411`).

## Try it

```bash
POST http://localhost:8080/cep
Content-Type: application/json

{"cep": "01310100"}
```

`api.http` has ready requests for a valid CEP, an invalid one, a non-string CEP, and a well-formed but nonexistent one.

## API

| Scenario | Status | Body |
|---|---|---|
| Valid CEP | 200 | `{"city": "São Paulo", "temp_C": 28.5, "temp_F": 83.3, "temp_K": 301.65}` |
| CEP is not 8 digits, or not a string | 422 | `{"message": "invalid zipcode"}` |
| CEP is well-formed but not found | 404 | `{"message": "can not find zipcode"}` |

## Viewing traces

Open [http://localhost:9411](http://localhost:9411) after making a request. Each request produces one trace spanning both services:

- `POST /cep` (service-a, server span)
- `HTTP POST` to service-b (service-a, client span, propagates the `traceparent` header)
- `POST /weather` (service-b, server span)
- `cep-lookup` (service-b, manual span around the ViaCEP call)
- `weather-lookup` (service-b, manual span around the WeatherAPI call)

## Architecture

Each service is its own Go module (`service-a/`, `service-b/`), independently buildable and deployable, following the same Clean Architecture split used in `cep-weather-api`:

- `internal/entity`: CEP validation, `Weather` conversion (service-b only), sentinel errors
- `internal/usecase`: `ForwardCEPUseCase` (service-a) and `GetWeatherByCEPUseCase` (service-b). Both depend on interfaces, not concrete clients, so they're unit-testable without real HTTP calls or a collector
- `internal/infra/web`: HTTP handlers
- `internal/infra/serviceb` (service-a): forwards the validated CEP to service-b and relays its response as-is
- `internal/infra/viacep`, `internal/infra/weatherapi` (service-b): external API clients
- `internal/infra/otel`: tracer provider setup, OTLP/gRPC exporter to the collector
- `cmd/service-a`, `cmd/service-b`: wiring and startup

`otelhttp` wraps each service's HTTP handler and service-a's outbound client, giving automatic request/response spans and trace propagation for free. The two calls the challenge asks to be measured explicitly, the CEP lookup and the temperature lookup, get their own manual spans (`tracer.Start`/`span.End`) inside `GetWeatherByCEPUseCase.Execute`, nested under service-b's server span.

## Run tests

```bash
cd service-a && go test ./...
cd service-b && go test ./...
```
