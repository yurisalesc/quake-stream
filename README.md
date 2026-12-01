# QuakeStream

Pipeline em Go para consumir eventos sísmicos reais do USGS, normalizá-los, persistir dados no SQLite e disponibilizar consultas por API HTTP.

## Objetivo

O projeto exercita conceitos comuns em aplicações de dados e integração:

- consumo de uma API externa;
- parsing de GeoJSON;
- normalização de dados;
- testes automatizados;
- idempotência;
- persistência em SQLite;
- API HTTP.

## Estado atual

Nesta primeira etapa, o projeto contém:

- uma API HTTP mínima com `GET /health`;
- o modelo interno `domain.Earthquake`;
- tipos privados que representam o payload GeoJSON do USGS;
- normalização de um evento bruto para o modelo de domínio;
- parser baseado em `io.Reader`;
- testes para a normalização e o parsing.

## Estrutura

```text
.
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   └── earthquake.go
│   └── usgs/
│       ├── normalize.go
│       ├── normalize_test.go
│       ├── parse.go
│       └── types.go
└── go.mod