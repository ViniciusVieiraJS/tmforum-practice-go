# TMForum Go (Microservices)

Implementação em Go orientada a microserviços com dois componentes independentes:

- `customer-service`
- `order-service`

## Pré-requisitos

- Go 1.26+
- Docker + Docker Compose

## Quickstart (recomendado)

Subir banco + serviços:

```bash
docker compose up -d postgres customer-service order-service
```

Verificar status:

```bash
docker compose ps
```

Parar stack:

```bash
docker compose down
```

Parar e remover volumes (reaplicar schema do zero):

```bash
docker compose down -v
```

## Endpoints

- Customer API: `http://localhost:8081`
- Order API: `http://localhost:8082`
- Customer OpenAPI: `http://localhost:8081/openapi.yaml`
- Order OpenAPI: `http://localhost:8082/openapi.yaml`

## Executar local sem compose (apenas apps)

> Requer PostgreSQL já disponível com DSN compatível.

Copie o exemplo de variáveis e ajuste se necessário:

```bash
cp .env.example .env
```

No PowerShell (Windows):

```powershell
Copy-Item .env.example .env
```

Em terminais separados:

```bash
go run ./cmd/customer-service
go run ./cmd/order-service
```

## Estrutura principal

- `cmd/customer-service`: entrypoint do microserviço de cliente
- `cmd/order-service`: entrypoint do microserviço de pedido
- `internal/api`: handlers HTTP
- `internal/services`: regras por domínio
- `internal/orchestration`: orquestração de fluxo de pedido
- `db/init`: migrations SQL versionadas
- `docs/customer_openapi.yaml`: contrato Customer
- `docs/order_openapi.yaml`: contrato Order

## Migrações

As migrações são SQL versionadas em `db/init`.
O schema é aplicado na inicialização de banco vazio pelo entrypoint oficial do Postgres no container.

Para detalhes operacionais de banco, veja `db/README.md`.
