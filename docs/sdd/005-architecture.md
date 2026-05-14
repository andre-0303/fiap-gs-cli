# Arquitetura Proposta

## Estilo Arquitetural

Aplicação CLI local com arquitetura **modular em camadas**. Dependências fluem para dentro — `domain` não conhece `storage` nem `tui`. Cada camada depende apenas da camada interna ao seu nível.

---

## Estrutura de Diretórios

```
fiap-gs-cli/
├── main.go                  # Entry point — inicializa Cobra
├── cmd/                     # Comandos CLI (Cobra)
│   ├── root.go              # Comando raiz + flags globais
│   ├── init.go              # fiap-gs init
│   ├── start.go             # fiap-gs start (TUI)
│   ├── validate.go          # fiap-gs validate
│   └── task.go              # fiap-gs task [add|list|update|remove]
├── internal/
│   ├── domain/              # Entidades e regras de negócio puras
│   │   ├── project.go
│   │   ├── delivery_item.go
│   │   └── task.go
│   ├── app/                 # Casos de uso (orquestração)
│   │   ├── init_project.go
│   │   ├── toggle_delivery.go
│   │   ├── validate.go
│   │   └── task_manager.go
│   ├── storage/             # Leitura/escrita JSON
│   │   ├── reader.go
│   │   └── writer.go
│   └── tui/                 # Interface interativa (BubbleTea)
│       ├── dashboard.go
│       ├── checklist.go
│       └── tasks.go
└── gs-project.json          # Estado persistido (gerado em runtime)
```

---

## Responsabilidade de Cada Camada

| Camada | Responsabilidade |
| --- | --- |
| `cmd/` | Parsear argumentos, chamar use case, exibir resultado ou erro |
| `internal/app/` | Orquestrar lógica de negócio, coordenar domain + storage |
| `internal/domain/` | Entidades puras, validações, cálculos de progresso |
| `internal/storage/` | Serializar/deserializar JSON, tratar arquivo ausente ou corrompido |
| `internal/tui/` | Renderizar interface interativa via BubbleTea |

---

## Fluxo Interno

```
[Usuário]
    │
    ▼
[cmd/] — parseia comando e args
    │
    ▼
[app/] — executa caso de uso
    │        │
    ▼        ▼
[domain/]  [storage/] — carrega/salva gs-project.json
    │
    ▼
[tui/] — exibe resultado interativo (quando aplicável)
    │
    ▼
[Usuário] — vê output no terminal
```

---

## Propagação de Erros

Erros seguem o fluxo inverso: `storage` → `app` → `cmd` → output no terminal com mensagem descritiva. Nenhuma camada lança `panic` em erro recuperável.

---

## Localização do Estado

`gs-project.json` criado no diretório onde `fiap-gs init` é executado. Todos os comandos subsequentes esperam o arquivo no diretório de trabalho atual.

---

## Stack Técnica

| Componente | Tecnologia |
| --- | --- |
| Linguagem | Go 1.21+ |
| CLI framework | [Cobra](https://github.com/spf13/cobra) |
| TUI | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Estilo TUI | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| Persistência | JSON local (`encoding/json`) |
