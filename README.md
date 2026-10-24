# API de usuários em Go

API REST simples para cadastrar e gerenciar usuários com persistência local em SQLite. Este projeto foi criado **exclusivamente para fins de estudo e aprendizado**, com foco em APIs HTTP, validação, persistência e testes automatizados.

## Tecnologias

- Go 1.23 ou superior e Go Modules.
- `net/http`, `database/sql`, `encoding/json` e `testing` da biblioteca padrão.
- SQLite por meio do driver `modernc.org/sqlite`, uma implementação em Go sem dependência de biblioteca C externa. O driver é necessário porque a biblioteca padrão do Go não inclui um driver SQLite.
- Postman Collection v2.1.

## Pré-requisitos

- Go 1.23 ou superior instalado e disponível no `PATH`.
- Não é necessário instalar SQLite, Docker, GCC ou configurar um servidor de banco para compilar, executar e testar a aplicação.
- O detector de condições de corrida (`-race`) depende do suporte da plataforma/compilador C. No Windows, pode ser necessário instalar um toolchain GCC compatível e habilitar CGO.

## Instalação e execução

Na pasta do projeto:

```powershell
go mod download
go run ./cmd/api
```

Na primeira execução, a aplicação cria automaticamente `data/users.db` e a tabela `users`. A inicialização seguinte reutiliza o banco e preserva os dados existentes. O diretório `data/` é ignorado pelo Git.

Configurações opcionais por variável de ambiente:

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `PORT` | `8080` | Porta HTTP da API, sem dois-pontos. |
| `DATABASE_PATH` | `data/users.db` | Caminho do arquivo SQLite. |

Exemplo no PowerShell:

```powershell
$env:PORT = "8090"
$env:DATABASE_PATH = "data/estudo.db"
go run ./cmd/api
```

Acesse `http://localhost:8080/health` para verificar a aplicação. O encerramento por Ctrl+C solicita o desligamento gracioso do servidor.

## Testes e verificações

```powershell
go test ./...
go test -race ./...
go build ./cmd/api
go vet ./...
go fmt ./...
```

Os testes criam bancos temporários isolados e não alteram o banco local de desenvolvimento. `go test -race ./...` pode exigir CGO e um compilador C na plataforma utilizada.

## Endpoints

Todos os corpos e respostas de sucesso usam JSON, exceto `DELETE`, que responde sem corpo.

| Método | Rota | Resultado esperado |
| --- | --- | --- |
| `GET` | `/health` | `200` e `{"status":"ok"}`; `503` se não conseguir acessar o banco. |
| `POST` | `/users` | Cria usuário, `201` e o objeto com ID gerado. |
| `GET` | `/users` | Lista usuários, `200` e array JSON (inclusive `[]` sem registros). |
| `GET` | `/users/{id}` | Retorna usuário, `200`; `400` para ID inválido ou `404` se não existir. |
| `PUT` | `/users/{id}` | Atualização completa, `200`; `400` para dados/ID inválidos ou `404` se não existir. |
| `DELETE` | `/users/{id}` | Exclui usuário, `204`; `400` para ID inválido ou `404` se não existir. |

Os campos de criação e atualização são `name`, `email` e `birth_date` (`YYYY-MM-DD`). O `id` é gerado pelo banco e não pode ser enviado. Campos ausentes, extras, JSON malformado, e-mail inválido, data inválida ou futura resultam em `400`. Métodos não permitidos retornam `405`; rotas inexistentes retornam `404`. As mensagens de erro seguem o formato `{"error":"mensagem"}` e não expõem detalhes internos do banco.

Exemplo de criação:

```json
{
  "name": "João Silva",
  "email": "joao@example.com",
  "birth_date": "1995-06-15"
}
```

Exemplo com cURL no PowerShell:

```powershell
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"João Silva","email":"joao@example.com","birth_date":"1995-06-15"}'
curl.exe http://localhost:8080/users
curl.exe http://localhost:8080/users/1
curl.exe -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" -d '{"name":"João Silva Atualizado","email":"joao@example.com","birth_date":"1995-06-15"}'
curl.exe -i -X DELETE http://localhost:8080/users/1
```

## Postman

Importe `postman/users-api.postman_collection.json` pelo menu **Import** do Postman. A variável de collection `baseUrl` já usa `http://localhost:8080`; a variável `userId` é preenchida automaticamente pela requisição **Criar usuário** quando ela retorna `201`.

Ordem sugerida: **Verificar saúde da API**; em **Users - CRUD**, execute **Criar usuário**, **Listar usuários**, **Buscar usuário por ID**, **Atualizar usuário** e **Excluir usuário**. Em seguida, execute as requisições de **Validation - Errors**. A requisição de busca por ID da pasta de erros usa um ID improvável de existir (`999999999`).

## Estrutura do projeto

```text
.
├── cmd/api/main.go
├── internal/
│   ├── api/                 # handlers HTTP e formato comum de erros
│   ├── config/              # configuração por ambiente
│   ├── database/            # abertura SQLite e migration embarcada
│   │   └── migrations/
│   ├── health/              # health check e teste
│   └── user/                # modelo, validação, persistência e testes
├── postman/users-api.postman_collection.json
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```
