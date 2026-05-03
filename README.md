# Sistema de Consulta de Temperatura por CEP

Sistema distribuído em duas partes para consulta de temperatura atual baseada em CEP (Código de Endereçamento Postal) brasileiro.

## Arquitetura

```
Cliente → Serviço A (Porta 8080) → Serviço B (Porta 8081) → APIs Externas
                                    ↓
                              OpenTelemetry Collector
                                    ↓
                                Zipkin (Porta 9411)
```

### Serviço A - Input (cmd/service-a)
- **Endpoint:** `POST /temperature`
- **Payload:** `{"cep": "29902555"}`
- **Função:** Valida o formato do CEP e encaminha para o Serviço B

### Serviço B - Orquestração (cmd/service-b)
- **Endpoint:** `GET /temperature/{cep}`
- **Função:** 
  1. Consulta ViaCEP para obter a cidade
  2. Consulta Open-Meteo API para obter a temperatura
  3. Retorna as temperaturas em Celsius, Fahrenheit e Kelvin

### Resposta de Sucesso
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

## Execução com Docker Compose

### Pré-requisitos
- Docker
- Docker Compose

### Passos

1. **Iniciar todos os serviços:**
```bash
docker-compose up --build
```

2. **Fazer uma requisição:**
```bash
curl -X POST http://localhost:8080/temperature \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'
```

3. **Visualizar traces no Zipkin:**
Acesse http://localhost:9412 para visualizar os traces distribuídos entre os serviços.

### Serviços em Execução

| Serviço | Porta | Descrição |
|---------|-------|-----------|
| service-a | 8080 | API de entrada (validação de CEP) |
| service-b | 8081 | Orquestração (busca cidade e temperatura) |
| otel-collector | 4317, 4318 | Coletor de traces OpenTelemetry |
| zipkin | 9412 | Interface web para visualização de traces |

## Execução Local (sem Docker)

### Pré-requisitos
- Go 1.22+
- Zipkin rodando localmente

### Passos

1. **Iniciar Zipkin:**
```bash
docker run -d -p 9411:9411 openzipkin/zipkin
```

2. **Iniciar Serviço B:**
```bash
go run ./cmd/service-b
```

3. **Iniciar Serviço A (em outro terminal):**
```bash
go run ./cmd/service-a
```

4. **Fazer requisição:**
```bash
curl -X POST http://localhost:8080/temperature \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'
```

## Tracing Distribuído

O sistema implementa tracing distribuído com OpenTelemetry:

- Cada serviço cria spans manuais para monitorar operações específicas
- O contexto de trace é propagado entre os serviços via HTTP headers
- Traces são exportados para o Zipkin via OTEL Collector

### Spans Criados

**Serviço A:**
- `handle-temperature-request` - Requisição principal
- `validate-cep` - Validação do CEP
- `call-service-b` - Chamada ao Serviço B

**Serviço B:**
- `handle-temperature-request` - Requisição recebida
- `get-temperature-by-cep` - Orquestração
- `get-location-viacep` - Consulta ViaCEP
- `geocode-city` - Geocodificação Open-Meteo
- `get-weather` - Consulta de clima

## APIs Externas Utilizadas

- **ViaCEP** - Busca de cidade pelo CEP (gratuita)
- **Open-Meteo** - API de clima (gratuita, sem necessidade de chave API)