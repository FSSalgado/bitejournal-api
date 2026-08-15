# Plano de pacotes — Bitejournal API

Ritmo flexível: termine **um** pacote por sessão. Você implementa; o agente revisa (skills Go), não escreve a feature no seu lugar.

Stack: **Chi + JWT Bearer + Postgres + uploads locais**.

---

## Bloco A — Base Go

- [x] **A1** Ferramentas + módulo (`go mod init`, `go run .`)
- [x] **A2** Errors / structs / interfaces (ex.: `ParseRating`)
- [x] **A3** Table-driven tests
- [x] **A4** Context (`WithTimeout`) ≈ CancellationToken

## Bloco B — Esqueleto HTTP

- [x] **B1** Layout: `cmd/api`, `internal/...`, `migrations/`, `uploads/`
- [x] **B2** Chi + `GET /health` + graceful shutdown
- [ ] **B3** Config por env (`DATABASE_URL`, `JWT_SECRET`, `UPLOAD_DIR`, `HTTP_ADDR`)

## Bloco C — Postgres

- [ ] **C1** Docker Compose com Postgres
- [ ] **C2** Migrations (`users`)
- [ ] **C3** Pool DB + ping no boot
 
## Bloco D — Auth JWT

- [ ] **D1** `POST /auth/register` (hash bcrypt/argon2)
- [ ] **D2** `POST /auth/login` → JWT
- [ ] **D3** Middleware Bearer → `userID` no context; `GET /me`
- [ ] **D4** Testes auth (register/login/401/`/me`)

## Bloco E — Reviews

- [ ] **E1** Tabela `reviews` (description, rating 1–5, photo_path, user_id)
- [ ] **E2** `POST /reviews` (sem foto)
- [ ] **E3** `GET /reviews`, `GET /reviews/{id}` (leitura pública)
- [ ] **E4** Update/Delete só do dono
- [ ] **E5** Validação de domínio → 400

## Bloco F — Fotos

- [ ] **F1** Upload multipart → `uploads/`
- [ ] **F2** Servir arquivo com path seguro
- [ ] **F3** Limites tipo/tamanho

## Bloco G — Acabamento local

- [ ] **G1** Erros HTTP JSON consistentes
- [ ] **G2** `slog` (method/path/status/duration)
- [ ] **G3** Teste de integração ponta a ponta
- [ ] **G4** README com passos de subida + curls
- [ ] **G5** `golangci-lint` limpo

---

## Como pedir ajuda no chat

> Pacote B2 — só isso hoje. Explica o mapa .NET→Go em 5 linhas; eu implemento. No fim, review com skills (não reescreve).
