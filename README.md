# API de usuários em Go

## Sobre o projeto

API REST para cadastrar, listar, buscar, atualizar e excluir usuários (CRUD), com os dados salvos em um banco SQLite local. Cada usuário tem nome, e-mail e data de nascimento, e a API valida esses campos antes de gravar. Também há uma rota de health check que confirma se a aplicação e o banco estão funcionando.

Projeto criado para fins de estudo, com foco em APIs HTTP, validação, persistência e testes automatizados.

## Arquitetura

O projeto segue uma organização em camadas, em que cada camada conhece apenas a camada abaixo dela:

- **Entrada (`cmd/api`)**: lê a configuração, abre o banco, monta as rotas e inicia o servidor HTTP com desligamento gracioso.
- **Handlers HTTP (`internal/api`, `internal/health`)**: recebem a requisição, convertem JSON e devolvem respostas e erros em um formato padrão.
- **Serviço (`internal/user/service.go`)**: concentra as regras de negócio e a validação dos dados do usuário.
- **Repositório (`internal/user/repository.go`)**: executa as consultas SQL no banco.
- **Banco de dados (`internal/database`)**: abre o SQLite e aplica a migration que cria a tabela `users`.
- **Configuração (`internal/config`)**: lê `PORT` e `DATABASE_PATH` das variáveis de ambiente.

## Diagrama

![Diagrama de arquitetura do api-go](docs/arquitetura.svg)

## Linguagens e tecnologias

<table>
  <tr>
    <td align="center"><b>Linguagens</b></td>
    <td>
      <img src="https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white" alt="Go">
      <img src="https://img.shields.io/badge/SQL-4479A1?style=flat" alt="SQL">
    </td>
  </tr>
  <tr>
    <td align="center"><b>Back-end</b></td>
    <td>
      <img src="https://img.shields.io/badge/REST-0F172A?style=flat" alt="REST">
      net/http (biblioteca padrão)
    </td>
  </tr>
  <tr>
    <td align="center"><b>Banco de dados</b></td>
    <td>
      <img src="https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite&logoColor=white" alt="SQLite">
      driver modernc.org/sqlite (sem CGO)
    </td>
  </tr>
  <tr>
    <td align="center"><b>Testes</b></td>
    <td>
      <img src="https://img.shields.io/badge/Go_Test-00ADD8?style=flat&logo=go&logoColor=white" alt="Go Test">
    </td>
  </tr>
  <tr>
    <td align="center"><b>Ferramentas</b></td>
    <td>
      <img src="https://img.shields.io/badge/Postman-FF6C37?style=flat&logo=postman&logoColor=white" alt="Postman">
      Go Modules
    </td>
  </tr>
</table>

## Como executar

```bash
go mod download
go run ./cmd/api
```

Pré-requisito: Go 1.23 ou superior. Não é preciso instalar SQLite nem Docker. Na primeira execução o banco `data/users.db` é criado automaticamente, e a API sobe em `http://localhost:8080`.

Variáveis de ambiente opcionais:

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `PORT` | `8080` | Porta HTTP da API. |
| `DATABASE_PATH` | `data/users.db` | Caminho do arquivo SQLite. |

Para rodar os testes e verificações:

```bash
go test ./...
go vet ./...
```

Os testes usam bancos temporários e não alteram o banco local.

## Detalhes do projeto

### Endpoints

| Método | Rota | Resultado |
| --- | --- | --- |
| `GET` | `/health` | `200` com `{"status":"ok"}`, ou `503` se o banco estiver indisponível. |
| `POST` | `/users` | Cria usuário e retorna `201`. |
| `GET` | `/users` | Lista usuários (`200`). |
| `GET` | `/users/{id}` | Retorna o usuário (`200`), `400` para ID inválido ou `404`. |
| `PUT` | `/users/{id}` | Atualiza o usuário (`200`), `400` ou `404`. |
| `DELETE` | `/users/{id}` | Exclui o usuário (`204`), `400` ou `404`. |

Os campos aceitos são `name`, `email` e `birth_date` (`YYYY-MM-DD`). Dados inválidos, campos extras ou data futura retornam `400`, e os erros seguem o formato `{"error":"mensagem"}`.

Exemplo:

```bash
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" \
  -d '{"name":"João Silva","email":"joao@example.com","birth_date":"1995-06-15"}'
```

### Postman

Importe `postman/users-api.postman_collection.json` no Postman. A variável `baseUrl` já aponta para `http://localhost:8080`, e `userId` é preenchida automaticamente pela requisição **Criar usuário**.

## Estrutura de pastas

```text
.
├── cmd/api/            # ponto de entrada da aplicação
├── internal/
│   ├── api/            # handlers HTTP e formato de erros
│   ├── config/         # configuração por variáveis de ambiente
│   ├── database/       # conexão SQLite e migrations
│   ├── health/         # rota de health check
│   └── user/           # modelo, serviço, repositório e testes
└── postman/            # collection para testar a API
```
