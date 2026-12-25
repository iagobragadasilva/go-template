# app-template

Ponto de partida para um serviço em Go: o básico já montado e funcionando,
para começar um projeto novo escrevendo a lógica dele, não a estrutura.

O que já vem pronto:

- **Linha de comando** com [cobra](https://github.com/spf13/cobra): `serve`, `migrate`, `version`.
- **Configuração em camadas** com [viper](https://github.com/spf13/viper): opção de linha de comando, variável de ambiente, arquivo e padrão, nessa ordem.
- **API REST** com [chi](https://github.com/go-chi/chi) em `/api/v1`, com um formato único de erro.
- **Front SvelteKit** (Svelte 5, Tailwind 4) servido em todo o resto, embutido no executável.
- **Banco SQLite** com [bun](https://bun.uptrace.dev), migrações aplicadas ao iniciar.
- **Um exemplo completo** (notas) que atravessa tudo: página, API, banco e testes.
- **Makefile** como interface única, usada por você e pelo CI.

O resultado do build é um arquivo só (`dist/app-template`), sem dependências.

## Requisitos

- Go 1.27 ou mais novo
- [Bun](https://bun.sh) 1.5 ou mais novo (o de JavaScript), para o front; versões antigas podem travar no build. Não precisa de Node: `web/bunfig.toml` faz tudo rodar no Bun
- make

## Começar um projeto a partir daqui

No GitHub, use o botão **Use this template** (ou clone e apague a pasta `.git`).
Depois, troque o nome do modelo pelo do seu projeto:

```bash
make rename MODULE=github.com/voce/meu-app
```

Isso troca o caminho do módulo Go, o nome do programa e o prefixo das variáveis
de ambiente (`APP_TEMPLATE_` vira `MEU_APP_`). Confira com `git diff`.

## Uso do dia a dia

```bash
make setup    # instala as dependências (uma vez)
make dev      # API em :8080 e front em :5173, com recarga automática do front
make check    # formatação, vet, eslint e testes: o mesmo que o CI roda
make build    # compila o front e depois o executável
make run      # roda o executável compilado
```

`make` sozinho lista todos os alvos.

Em desenvolvimento, abra o endereço do Vite (`http://localhost:5173`): ele
serve a página e repassa `/api` para o servidor Go. Mudou código Go, reinicie o
`make dev`. Em produção não existe Vite: o executável serve as duas coisas.

## Configuração

Cada ajuste é procurado nesta ordem, e o primeiro encontrado vale:

| Onde                 | Exemplo                      |
| -------------------- | ---------------------------- |
| opção                | `--port 9000`                |
| variável de ambiente | `APP_TEMPLATE_PORT=9000`     |
| arquivo              | `port: 9000` em `config.yaml` |
| padrão               | `8080`                       |

O arquivo é `~/.config/app-template/config.yaml`. O próprio programa o cria na
primeira vez que roda, com todos os ajustes e os valores padrão: edite e inicie
de novo. Ele nunca muda um arquivo que já existe; se você apagar o seu, o
próximo início cria outro.

Para usar outro arquivo, indique com `--config` ou deixe um `config.yaml` na
pasta de onde o programa é iniciado. Qualquer um dos dois vale no lugar do
arquivo de `~/.config`.

Para criar um ajuste novo: um campo em `Config`, um padrão em `Load`
([internal/config/config.go](internal/config/config.go)), o mesmo valor em
[default.yaml](internal/config/default.yaml) (o arquivo que o programa cria) e,
se ele tiver opção de linha de comando, a declaração em `cmd/` e uma linha na
tabela `flags`.

## Como o código está dividido

```
main.go                 só chama cmd.Execute
cmd/                    um arquivo por comando; serve.go monta as peças
internal/config/        flags + ambiente + arquivo -> uma struct Config
internal/database/      abre o banco e aplica as migrações
internal/database/migrations/   uma mudança de tabela por arquivo
internal/notes/         um assunto completo (o exemplo)
internal/httpjson/      leitura e escrita do JSON da API, num formato só
internal/api/           o roteador de /api/v1: pendura os assuntos que recebe
internal/web/           o front compilado, embutido no executável
internal/server/        junta API e front no mesmo endereço
web/                    o projeto SvelteKit
scripts/rename.sh       troca o nome do modelo pelo do seu projeto
```

O código é organizado por assunto, não por camada. Tudo o que é de notas mora
em `internal/notes`:

| Arquivo                | Papel                                                   |
| ---------------------- | ------------------------------------------------------- |
| `note.go`              | o tipo `Note` e os erros que o assunto conhece          |
| `handler.go`           | HTTP: lê o pedido, chama o service, escreve a resposta  |
| `service.go`           | as regras (o que é uma nota válida)                     |
| `repository.go`        | a interface: o que o service precisa do armazenamento   |
| `repository_sqlite.go` | essa interface no SQLite, com bun                       |

Cada peça recebe a de baixo pelo construtor, e ninguém cria a própria
dependência. Quem monta tudo, e só ele, é `cmd/serve.go`:

```go
notesRepository := notes.NewSQLiteRepository(db)
notesService := notes.NewService(notesRepository)
notesHandler := notes.NewHandler(notesService, log)

v1 := api.New(api.Deps{Log: log, Version: root.Version, Ping: db.PingContext, Notes: notesHandler})
```

Como o service depende da interface e não do SQLite, as regras são testadas
com um repositório falso em memória (`service_test.go`), sem banco.

### As rotas

| Endereço           | Quem responde                                         |
| ------------------ | ----------------------------------------------------- |
| `/api/v1/...`      | a API, sempre em JSON                                 |
| `/api/...` (resto) | erro 404 em JSON, nunca a página                      |
| um arquivo do front | o arquivo (os de `_app/immutable/` com cache longo)  |
| qualquer outra coisa | `index.html`, e a página decide o que mostrar       |

Um erro da API tem sempre esta forma:

```json
{ "error": { "code": "not_found", "message": "it does not exist" } }
```

## Acrescentar uma coisa nova

O pacote das notas é o molde. Para um assunto `tarefas`:

1. **Tabela:** um arquivo em `internal/database/migrations/` com o nome
   `AAAAMMDDHHMMSS_create_tarefas.go`. Nunca edite uma migração que já rodou em
   algum lugar; escreva outra.
2. **Pacote:** copie `internal/notes` para `internal/tarefas` e troque os nomes
   e os campos.
3. **Montagem:** em `cmd/serve.go`, crie repositório, service e handler; em
   `internal/api/api.go`, um campo em `Deps` e uma linha `r.Mount`.
4. **Página:** as chamadas em `web/src/lib/api.ts` e uma rota em `web/src/routes/`.

Quando o seu projeto tiver os próprios assuntos, apague as notas: o pacote
`internal/notes`, a migração, as linhas delas em `serve.go` e `api.go`, a parte
de notas de `web/src/lib/api.ts` e a página de exemplo.

## Banco de dados

SQLite num arquivo dentro de `data_dir`, que por padrão é
`~/.local/share/app-template`. Assim o banco é sempre o mesmo, não importa de qual
pasta você inicia o programa.

Ele é aberto com três ajustes: modo WAL (quem lê não trava quem escreve), espera
de até 10 segundos quando o banco está ocupado, e chaves estrangeiras ligadas. O
driver é em Go puro, então o executável continua sendo um arquivo só.

```bash
./dist/app-template migrate          # aplica o que falta (o serve já faz isso)
./dist/app-template migrate status   # o que foi aplicado e o que está pendente
```

Para outro banco (Postgres, MySQL), a troca fica em um lugar só: a função
`Open` em [internal/database/database.go](internal/database/database.go), que escolhe o
driver e o dialeto.

## Antes de publicar um projeto feito com este modelo

- O servidor escuta em `127.0.0.1` por padrão. Para aceitar outras máquinas,
  use `0.0.0.0` e coloque autenticação: o modelo não traz nenhuma.
- `config.yaml`, a pasta `data/` e arquivos `.env` estão no `.gitignore`.
  Senhas e chaves nunca entram no repositório.

## Licença

[MIT](LICENSE). Use, copie e modifique à vontade.
