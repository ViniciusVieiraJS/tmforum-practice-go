# Banco de dados local para testes

Este projeto inclui um PostgreSQL local via Docker Compose.

## Subir banco

```bash
docker compose up -d
```

## Subir stack completo (banco + serviços)

```bash
docker compose up -d postgres customer-service order-service
```

## Verificar status

```bash
docker compose ps
```

## Conectar no banco (psql)

```bash
docker compose exec postgres psql -U tmforum -d tmforum
```

## Derrubar banco

```bash
docker compose down
```

## Derrubar e apagar dados (volume)

```bash
docker compose down -v
```

## Dados de conexão

- Host: `localhost`
- Porta: `5432`
- Database: `tmforum`
- User: `tmforum`
- Password: `tmforum`

## Migrações (SQL versionado)

As alterações de schema são versionadas em arquivos SQL dentro de `db/init`.

- Use numeração incremental por evolução do banco (ex.: `001_customer_schema.sql`, `002_order_schema.sql`, `003_order_add_status.sql`).
- Não usamos `AutoMigrate` da aplicação em runtime.
- O PostgreSQL aplica scripts de `db/init` na inicialização do banco vazio (entrypoint do container).

Se criar uma nova migração e quiser reaplicar tudo localmente:

```bash
docker compose down -v
docker compose up -d
```

## Executar serviços separados (Fase 2)

Em terminais diferentes:

```bash
go run ./cmd/customer-service
go run ./cmd/order-service
```

Ou via compose (já com rede interna entre serviços):

```bash
docker compose up -d customer-service order-service
```

- Customer API: `http://localhost:8081`
- Order API: `http://localhost:8082`
- Customer OpenAPI: `http://localhost:8081/openapi.yaml`
- Order OpenAPI: `http://localhost:8082/openapi.yaml`
