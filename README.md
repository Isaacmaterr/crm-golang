CRM em Golang
Um sistema de CRM (Customer Relationship Management) desenvolvido em Go, projetado para gerenciar clientes, interações e atividades comerciais de forma eficiente.

## Como iniciar o projeto

### Opção 1 — Docker Compose (recomendado)

Sobe a API (Go), o frontend (React) e o banco (MySQL) de uma vez só.

1. Na raiz do repositório, suba os containers:
   ```bash
   docker-compose up --build
   ```
2. Aguarde o MySQL ficar saudável (o `healthcheck` do `mysql` controla a ordem de start).
3. Acesse:
   - API: http://localhost:8080
   - Frontend (React): http://localhost:3000
   - MySQL: localhost:3306 (user `user` / `root`, senha `password`)

O schema inicial é criado automaticamente a partir de `init.sql`.

### Opção 2 — Rodando manualmente

**Banco de dados**

1. Suba um MySQL local (ou use `docker-compose up mysql`) e execute `init.sql` para criar o schema.

**API (pasta `api/`)**

1. Configure as variáveis de ambiente (veja `api/CLAUDE.md` para a lista completa — `JWT_SECRET` é obrigatório).
2. Rode com hot reload:
   ```bash
   cd api
   air -c .air.api.toml
   ```
   ou diretamente:
   ```bash
   cd api
   go run cmd/api/main.go
   ```
3. A API fica disponível em http://localhost:8080.

**Frontend (pasta `crm/`)**

1. Instale as dependências e inicie o React:
   ```bash
   cd crm
   npm install
   npm start
   ```
2. O frontend fica disponível em http://localhost:3000 e consome a API em `REACT_APP_API_URL` (padrão `http://localhost:8080`).
