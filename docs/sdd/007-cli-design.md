# CLI Design

## Comando Raiz

```
fiap-gs [comando] [flags]
```

`--help` disponível em todos os comandos. Sem flags globais além de `--version`.

---

## Árvore de Comandos

```
fiap-gs
├── init <nome>          Cria novo projeto GS no diretório atual
├── start                Abre menu interativo (TUI)
├── validate             Valida pendências críticas e exibe countdown
└── task
    ├── add              Adiciona nova tarefa
    ├── list             Lista tarefas (com filtros opcionais)
    ├── update <id>      Atualiza status de tarefa
    └── remove <id>      Remove tarefa
```

---

## Especificação dos Comandos

### `fiap-gs init <nome>`

Cria `gs-project.json` no diretório atual.

```
fiap-gs init "Projeto IoT"
```

**Interações em sequência:**

1. Solicita deadline: `Deadline do GS (YYYY-MM-DD): `
2. Cria arquivo JSON com entregas padrão
3. Exibe confirmação

**Output de sucesso:**
```
✓ Projeto "Projeto IoT" criado com sucesso.
  Deadline: 15/06/2025 (6 dias restantes)
  Execute 'fiap-gs start' para abrir o painel.
```

**Erro — projeto já existe:**
```
✗ Projeto já inicializado neste diretório.
  Use 'fiap-gs start' para abrir, ou delete gs-project.json para reiniciar.
```

---

### `fiap-gs start`

Abre interface TUI (BubbleTea) com dashboard + menu de navegação.

```
fiap-gs start
```

Sem flags. Requer `gs-project.json` no diretório atual.

**Erro — projeto não encontrado:**
```
✗ Nenhum projeto encontrado neste diretório.
  Execute 'fiap-gs init "Nome"' para começar.
```

---

### `fiap-gs validate`

Executa validação sem abrir TUI. Útil para checagem rápida no terminal.

```
fiap-gs validate
```

**Output:**
```
Projeto: Projeto IoT
Deadline: 15/06/2025 — 3 dias, 14 horas restantes

⚠ CRÍTICOS (2 itens):
  • Business Model Canvas  [Pitch]
  • Diagrama de arquitetura  [Modelagem]

ℹ PENDENTES (3 itens):
  • Vídeo de demonstração  [Pitch]
  • README do repositório  [Figma]
  • Protótipo navegável  [Figma]

Progresso geral: 45%
```

**Output — sem pendências críticas:**
```
✓ Nenhum bloqueador encontrado.
  Progresso geral: 80%
```

---

### `fiap-gs task add`

Adiciona tarefa interativamente.

```
fiap-gs task add
```

**Interações em sequência:**

1. `Título da tarefa: `
2. `Responsável: `
3. `Prazo (YYYY-MM-DD): `

**Output:**
```
✓ Tarefa "Criar diagrama ER" adicionada. ID: task-003
```

---

### `fiap-gs task list`

Lista tarefas com status visual.

```
fiap-gs task list [--status <status>] [--assignee <nome>]
```

**Flags:**

| Flag | Valores | Descrição |
| --- | --- | --- |
| `--status` | `pending`, `in_progress`, `done` | Filtra por status |
| `--assignee` | string | Filtra por responsável |

**Output:**
```
Tarefas do projeto "Projeto IoT"

[ ] task-001  João   Modelagem ER        vence amanhã
[→] task-002  Maria  Protótipo Figma     vence hoje    ← em andamento
[✓] task-003  Pedro  Setup repositório   concluída
```

---

### `fiap-gs task update <id>`

Atualiza status de tarefa.

```
fiap-gs task update task-001
```

**Interação:**
```
Status atual: pending
Novo status [pending|in_progress|done]: in_progress

✓ Tarefa task-001 atualizada para "in_progress".
```

---

### `fiap-gs task remove <id>`

Remove tarefa pelo ID.

```
fiap-gs task remove task-001
```

**Confirmação:**
```
Remover "Modelagem ER"? (s/N): s
✓ Tarefa removida.
```

**Erro — ID não encontrado:**
```
✗ Tarefa "task-999" não encontrada.
```

---

## Convenções de Output

| Prefixo | Significado |
| --- | --- |
| `✓` | Sucesso |
| `✗` | Erro |
| `⚠` | Alerta crítico |
| `ℹ` | Informativo / pendente não crítico |
| `[→]` | Em andamento |
| `[✓]` | Concluído |
| `[ ]` | Pendente |

---

## Formato de Datas

- Input do usuário: `YYYY-MM-DD`
- Output para o usuário: `DD/MM/YYYY`
- Armazenamento interno (JSON): ISO 8601 (`2025-06-15T23:59:00Z`)
