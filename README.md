# go-api-vitrine

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker&logoColor=white)](https://www.docker.com/)
[![Tests](https://img.shields.io/badge/tests-passing-1D9E75?style=flat)](#testes)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat)](LICENSE)

API REST de gerenciamento de produtos construída em Go.  
Projeto criado para demonstrar organização de código, testes unitários e boas práticas de backend.

---

## Stack

| Camada | Tecnologia |
|---|---|
| Linguagem | Go 1.21 |
| Framework HTTP | Echo v4 |
| Banco de dados | PostgreSQL 16 |
| Storage alternativo | In-memory (sem dependências externas) |
| Containerização | Docker + Docker Compose |

---

## Endpoints

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/health` | Health check |
| `GET` | `/products` | Lista todos os produtos |
| `POST` | `/products` | Cria um produto |
| `GET` | `/products/:id` | Busca produto por ID |
| `PATCH` | `/products/:id` | Atualiza campos parcialmente |
| `DELETE` | `/products/:id` | Remove um produto |

---

## Como rodar

### Sem banco (in-memory) — mais rápido para explorar

```bash
git clone https://github.com/robert-kennedy-devops/go-api-vitrine.git
cd go-api-vitrine
go run ./cmd/api
# API disponível em http://localhost:8080
```

Sem nenhuma variável de ambiente configurada, a API sobe com armazenamento em memória — nenhuma dependência externa necessária.

### Com PostgreSQL via Docker

```bash
cp .env.example .env
docker compose up -d
```

O PostgreSQL inicializa automaticamente com o schema em `docs/schema.sql`.

---

## Exemplos de uso

```bash
# Criar produto
curl -s -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Teclado Mecânico","description":"Switch red","price":350.00,"stock":15}' | jq

# Listar produtos
curl -s http://localhost:8080/products | jq

# Buscar por ID
curl -s http://localhost:8080/products/1 | jq

# Atualizar preço (PATCH parcial — só envia o que mudar)
curl -s -X PATCH http://localhost:8080/products/1 \
  -H "Content-Type: application/json" \
  -d '{"price":299.90}' | jq

# Remover produto
curl -s -X DELETE http://localhost:8080/products/1
```

---

## Arquitetura

```
go-api-vitrine/
├── cmd/api/
│   └── main.go              # Entrypoint: wiring de dependências e startup
├── internal/
│   ├── model/
│   │   └── product.go       # Structs e validação de input
│   ├── repository/
│   │   ├── memory.go        # Implementação in-memory (thread-safe com sync.RWMutex)
│   │   └── postgres.go      # Implementação PostgreSQL
│   ├── service/
│   │   ├── product.go       # Regras de negócio (validação, orquestração)
│   │   └── product_test.go  # Testes unitários do service
│   └── handler/
│       └── product.go       # Handlers HTTP (Echo), parse e serialização
├── docs/
│   └── schema.sql           # Schema PostgreSQL
├── Dockerfile               # Build multi-stage (builder + alpine runtime)
├── docker-compose.yml
└── .env.example
```

### Decisões de design

**Repository pattern** — `service` depende da interface `ProductRepository`, não de uma implementação concreta. Isso permite:
- rodar testes sem banco de dados
- trocar PostgreSQL por outro storage sem alterar nenhuma outra camada

**Injeção de dependência manual** — sem framework de DI. O `main.go` monta as dependências explicitamente: repo → service → handler. Fácil de ler, fácil de testar.

**PATCH parcial com ponteiros** — `UpdateProductInput` usa `*string` e `*float64` para distinguir "campo não enviado" de "campo enviado com zero value". Padrão comum em APIs REST Go.

**Storage automático** — se `DATABASE_URL` não estiver definido, sobe com in-memory. Facilita onboarding e CI sem infra externa.

---

## Testes

Os testes cobrem service e repositório, sem dependência de banco de dados.

```bash
go test ./...
```

```
ok  github.com/robert-kennedy-devops/go-api-vitrine/internal/repository
ok  github.com/robert-kennedy-devops/go-api-vitrine/internal/service
```

Casos cobertos:

**Service** — criação válida, nome vazio, preço negativo, estoque negativo, busca por ID válido e inválido, listagem vazia e com múltiplos itens, update parcial, update com preço negativo, update em produto inexistente, delete com sucesso e inexistente.

**Repository** — create + get, incremento de IDs, not found, update parcial preservando campos não enviados, delete duplo, lista vazia, 50 goroutines criando em paralelo (race condition test).

```bash
# Com race detector
go test -race ./...
```

---

## Variáveis de ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `DATABASE_URL` | _(vazio)_ | DSN PostgreSQL. Se vazio, usa in-memory |
| `PORT` | `8080` | Porta do servidor HTTP |

---

## Schema PostgreSQL

```sql
CREATE TABLE IF NOT EXISTS products (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255)   NOT NULL,
    description TEXT           NOT NULL DEFAULT '',
    price       NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    stock       INTEGER        NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);
```

---

## Autor

**Robert Kennedy** — Desenvolvedor Backend · Go · Manaus, AM  
[LinkedIn](https://www.linkedin.com/in/robert-kennedy-034687369/) · [GitHub](https://github.com/robert-kennedy-devops)
