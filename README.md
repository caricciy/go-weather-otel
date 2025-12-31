# Aplicação Go Weather com OpenTelemetry

Este projeto faz parte do laboratório da pós-graduação e fornece informações meteorológicas com base em um CEP (código postal brasileiro) fornecido. O sistema utiliza arquitetura de microservices com observabilidade completa via OpenTelemetry.

## Arquitetura

O projeto é composto por 2 microservices:

1. **Zipcode API** (Porta 8000): API de entrada que valida o CEP e orquestra a requisição
2. **Weather API** (Porta 8001): API interna que busca informações de temperatura

### Fluxo de Dados

A **Zipcode API** realiza a primeira validação do CEP. Após validação, requisita à **Weather API**, que busca o CEP na ViaCEP e, com base na cidade retornada, consulta a temperatura na WeatherAPI. As temperaturas são calculadas em Celsius, Fahrenheit e Kelvin, com rastreamento completo via OpenTelemetry.

## Pré-requisitos

- Docker e Docker Compose instalados
- Go 1.23+ instalado (para executar os testes localmente)

## Variáveis de Ambiente

### Weather Service

Certifique-se de configurar as seguintes variáveis no arquivo `.env`:

- `PORT`: Porta de execução do serviço (padrão: `8001`)
- `WEATHER_API_KEY`: Chave de API do [WeatherAPI](https://www.weatherapi.com/)
- `OTEL_COLLECTOR_ENDPOINT`: Endpoint do OpenTelemetry Collector (padrão: `otelcol:4317`)

### Zipcode Service

- `PORT`: Porta de execução do serviço (padrão: `8000`)
- `WEATHER_SERVICE_URL`: URL do Weather Service interno (padrão: `http://weather-api:8001`)

## Executando a Aplicação

### 1. Configure as variáveis de ambiente

Copie os arquivos de exemplo e configure as variáveis necessárias:

```bash
# Weather Service
cp weather/.env.example weather/.env

# Zipcode Service
cp zipcode/.env.example zipcode/.env
```

Edite os arquivos `.env` e configure principalmente a `WEATHER_API_KEY`.

### 2. Inicie os serviços com Docker Compose

```bash
docker compose up --build
```

Ou execute em background:

```bash
docker compose up --build -d
```

### 3. Acesse a aplicação

- **Zipcode API**: `http://localhost:8000`
- **Weather API**: `http://localhost:8001`
- **Jaeger (Tracing)**: `http://localhost:16686`
- **Prometheus (Metrics)**: `http://localhost:9090`

## Executando os Testes Unitários

Para executar os testes unitários, use os comandos `make` em cada serviço:

### Todos os testes

```bash
# Weather Service
cd weather && make test

# Zipcode Service
cd zipcode && make test
```

### Com coverage

```bash
# Weather Service
cd weather && make test-coverage

# Zipcode Service
cd zipcode && make test-coverage
```

## Construindo a Imagem Docker

Para construir as imagens Docker manualmente:

```bash
# Weather Service
cd weather && make docker-build

# Zipcode Service
cd zipcode && make docker-build
```

## Endpoints

### Zipcode API (Porta 8000)

#### Health Check
```bash
GET /health
```

Retorna o status de saúde da aplicação.

```bash
curl http://localhost:8000/health
```

#### Obter Clima por CEP
```bash
POST /
```

Recupera informações meteorológicas para o CEP fornecido.

**Request:**
```bash
curl -X POST http://localhost:8000 \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'
```

**Response (200 - Sucesso):**
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

**Códigos de Erro:**
- `422 Unprocessable Entity` - CEP inválido
- `404 Not Found` - CEP não encontrado
- `500 Internal Server Error` - Erro interno do servidor

### Weather API (Porta 8001)

#### Health Check
```bash
GET /health
```

```bash
curl http://localhost:8001/health
```

#### Obter Clima por CEP
```bash
GET /{cep}
```

```bash
curl http://localhost:8001/01310100
```

**Response (200 - Sucesso):**
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

## Exemplos de Uso

Teste os endpoints usando `curl`:

```bash
# Usando Zipcode API (recomendado)
curl -X POST http://localhost:8000 \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'

# Usando Weather API diretamente
curl http://localhost:8001/01310100

# Health checks
curl http://localhost:8000/health
curl http://localhost:8001/health
```

## Observabilidade

O projeto utiliza OpenTelemetry para fornecer observabilidade completa:

### Jaeger (Distributed Tracing)

- **URL**: http://localhost:16686
- Visualize traces distribuídos entre os microservices
- Acompanhe o fluxo completo de requisições

### Prometheus (Metrics)

- **URL**: http://localhost:9090
- Métricas disponíveis:
  - `weather_api_requests_total` - Total de requisições ao Weather API
  - Métricas de latência e erros

### Zipkin (Legacy)

- **URL**: http://localhost:9411
- Suporte adicional para visualização de traces

## Arquitetura Clean Architecture

Este projeto segue os princípios de **Clean Architecture** com separação clara de responsabilidades:

```
service/
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── entity/              # Domain models & interfaces
│   ├── usecase/             # Business logic
│   ├── data/                # Repositories (external APIs)
│   ├── handler/             # HTTP handlers
│   ├── infra/               # Infrastructure (server, router, factories)
│   └── util/                # Shared utilities
├── Dockerfile
├── Makefile
└── .env.example
```

### Camadas

- **Entity**: Modelos de domínio e interfaces de repositórios
- **UseCase**: Lógica de negócio isolada e testável
- **Data**: Implementação de repositórios para APIs externas
- **Handler**: Camada de apresentação HTTP
- **Infra**: Configuração de servidor, routers e factories

Para mais detalhes sobre a arquitetura, consulte [REFACTORING.md](REFACTORING.md).

## 🔍 Troubleshooting

### Serviços não iniciam

Verifique os logs dos containers:

```bash
docker compose logs weather-api
docker compose logs zipcode-api
```

Recrie os containers se necessário:

```bash
docker compose down -v
docker compose up --build
```

### Erro de conexão entre serviços

- Verifique se os nomes de serviço no `docker-compose.yaml` estão corretos
- Confirme que as portas não estão em uso:
  ```bash
  lsof -i :8000
  lsof -i :8001
  ```

### Dependências desatualizadas

```bash
cd weather && go mod tidy
cd zipcode && go mod tidy
```

## 📝 Licença

Este projeto é parte do desafio do curso Full Cycle - Pós-graduação Go Expert.
