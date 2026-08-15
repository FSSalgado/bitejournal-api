# Checklist de setup — Bitejournal API

Marque o que já tiver. Tudo abaixo é para **desenvolvimento local no Windows**.

---

## Obrigatório (antes do pacote A1)

- [ ] **Git** — versionar o repo  
  - Conferir: `git --version`  
  - Instalar: https://git-scm.com/download/win

- [ ] **Go (1.22+ recomendado; 1.24/1.25 ok se já tiver)** — toolchain  
  - Conferir: `go version`  
  - Instalar: https://go.dev/dl/  
  - Depois do install, **abra um terminal novo** e confira `GOPATH`/`GOROOT` se precisar: `go env GOPATH GOROOT`

- [ ] **Editor com Go** — Cursor (já usa) + extensão Go / gopls  
  - No Cursor: extensão **Go** (oficial) habilitada  
  - `gopls` costuma instalar sob demanda na 1ª abertura de `.go`

- [ ] **Pasta do projeto** — `D:\Programming\Repos\bitejournal-api`  
  - Conferir: pasta existe e é o workspace do Cursor

---

## Obrigatório a partir do Bloco C (Postgres)

- [ ] **Docker Desktop** — rodar Postgres sem instalar no Windows  
  - Conferir: `docker version` e `docker compose version`  
  - Instalar: https://www.docker.com/products/docker-desktop/  
  - Alternativa: Postgres nativo no Windows (https://www.postgresql.org/download/windows/) — Docker é mais simples para o lab

- [ ] **Cliente SQL (opcional mas útil)** — ver tabelas / debug  
  - Exemplos: [DBeaver](https://dbeaver.io/), [pgAdmin](https://www.pgadmin.org/), extensão SQL no Cursor, ou `psql` (vem com Postgres / image)

---

## Recomendado (qualidade / dia a dia)

- [ ] **golangci-lint** — lint unificado (Bloco G5; útil antes)  
  - Conferir: `golangci-lint version`  
  - Instalar (escolha uma):  
    - `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`  
    - ou instalador em https://golangci-lint.run/welcome/install/

- [ ] **curl** ou **HTTP client** — testar a API  
  - Windows 10+ já traz `curl`  
  - Conferir: `curl --version`  
  - Alternativas: [Bruno](https://www.usebruno.com/), Postman, REST Client no editor

- [ ] **Make / scripts** — opcional; no Windows PowerShell basta  
  - Não é necessário para o lab

---

## Ferramentas Go que instalamos **depois**, via `go install` (não precisa agora)

Instalar só quando o pacote pedir:

| Quando | Ferramenta | Para quê |
|--------|------------|----------|
| C2 | `golang-migrate` ou `goose` | migrations SQL |
| G5 | já listado: `golangci-lint` | lint |
| depois | `gopls` (se não auto) | language server |
| opcional | `staticcheck` | análise estática (golangci já cobre muito) |

Comandos típicos (quando chegar a hora):

```powershell
go install golang.org/x/tools/gopls@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

---

## Conta / rede

- [ ] Acesso à internet no `go mod tidy` / `go get` (proxy padrão `proxy.golang.org`)
- [ ] Se estiver atrás de proxy corporativo, configurar `GOPROXY` / `GOPRIVATE` conforme a empresa

---

## Skills Cursor (opcional, ajuda no estudo)

- [ ] Clonar skills Go do samber (review/idioms):  
  `git clone https://github.com/samber/cc-skills-golang.git $env:USERPROFILE\.cursor\skills\cc-skills-golang`

---

## Verificação rápida (cole no PowerShell)

```powershell
git --version
go version
go env GOPATH GOROOT
docker version
docker compose version
curl --version
golangci-lint version   # ok falhar até instalar
```

Expectativa mínima para **A1**: `git` + `go` OK.  
Expectativa para **C1**: também `docker` (ou Postgres local).

---

## Init do repo (se ainda não tiver `.git`)

No PowerShell, dentro de `D:\Programming\Repos\bitejournal-api`:

```powershell
cd D:\Programming\Repos\bitejournal-api
git init
go mod init bitejournal-api
```

(O `go mod init` é o coração do pacote **A1**.)
