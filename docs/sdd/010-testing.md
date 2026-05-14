# Testes Unitários

## Como rodar

```bash
# Todos os testes
go test ./...

# Com saída verbose (ver cada test case)
go test ./... -v

# Apenas domain
go test ./internal/domain/... -v

# Apenas storage
go test ./internal/storage/... -v

# Apenas app (use cases)
go test ./internal/app/... -v

# Com cobertura
go test ./... -cover

# Relatório de cobertura em HTML
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Estrutura dos testes

```
internal/
├── domain/
│   ├── project_test.go        19 casos — State e Project
│   ├── delivery_item_test.go   7 casos — DefaultDeliveries e Categories
│   └── task_test.go            9 casos — TaskStatus e Task
├── storage/
│   └── storage_test.go         5 casos — Load, Save, Exists
└── app/
    └── app_test.go            16 casos — use cases completos
```

**Total: 56 test cases, 34 funções de teste.**

---

## `internal/domain/`

Testes puramente unitários — sem I/O, sem arquivo.

### `project_test.go`

| Teste | O que verifica |
| --- | --- |
| `TestOverallProgress` | 5 sub-casos: empty, none done, 50%, 100%, arredondamento de 1/3 |
| `TestProgressByCategory` | Progresso isolado por categoria; categoria sem itens retorna 0 |
| `TestCriticalPending` | Retorna apenas `critical=true AND completed=false` |
| `TestNonCriticalPending` | Retorna apenas `critical=false AND completed=false` |
| `TestProjectIsExpired` | Deadline futuro → false; passado → true |
| `TestProjectDaysRemaining` | 72h → 2-3 dias; expired → 0 |

### `delivery_item_test.go`

| Teste | O que verifica |
| --- | --- |
| `TestDefaultDeliveriesNotEmpty` | Slice não vazio |
| `TestDefaultDeliveriesHaveRequiredFields` | Todos itens têm ID, Category, Title |
| `TestDefaultDeliveriesNoDuplicateIDs` | IDs únicos |
| `TestDefaultDeliveriesAllCategoriesPresent` | Pitch, Modelagem e Figma presentes |
| `TestDefaultDeliveriesHasCriticalPerCategory` | Cada categoria tem ≥1 item crítico |
| `TestDefaultDeliveriesAllNotCompleted` | Todos itens iniciam como `completed=false` |
| `TestCategories` | Retorna as 3 categorias esperadas |

### `task_test.go`

| Teste | O que verifica |
| --- | --- |
| `TestTaskStatusIsValid` | `pending/in_progress/done` → true; `""/"invalid"` → false |
| `TestTaskStatusLabel` | Label pt-br correto para cada status |
| `TestNewTaskID` | `nil` → `task-001`; 9 existentes → `task-010` |
| `TestIsOverdue` | 5 sub-casos: vencido pending/in_progress → true; vencido done → false; futuro → false; sem data → false |

---

## `internal/storage/`

Testes de integração leve — operam em `t.TempDir()` para isolar do projeto real.

**Convenção:** `inTempDir(t)` faz `os.Chdir` para um diretório temporário e restaura no `t.Cleanup`. Garante que `gs-project.json` nunca seja criado no repositório durante os testes.

| Teste | O que verifica |
| --- | --- |
| `TestLoadMissingFile` | `Load()` em dir vazio → `ErrNotFound` |
| `TestLoadCorruptedFile` | JSON inválido → `ErrCorrupted` |
| `TestSaveAndLoad` | Roundtrip: `Save()` → `Load()` preserva nome, deliveries, tasks |
| `TestExists` | `Exists()` false antes do `Save()`, true depois |
| `TestAtomicWrite` | Segundo `Save()` sobrescreve corretamente; `.tmp` não deixa resíduo |

---

## `internal/app/`

Testes de integração — cada teste inicia projeto limpo em `t.TempDir()`.

**Helpers:**
- `inTempDir(t)` — muda CWD para temp dir isolado
- `setupProject(t)` — cria temp dir + `InitProject` com params padrão
- `defaultInitParams()` — parâmetros de projeto com deadline +7 dias

### InitProject

| Teste | O que verifica |
| --- | --- |
| `TestInitProject_Success` | Cria JSON, popula projeto e deliveries padrão |
| `TestInitProject_EmptyName` | Nome vazio → erro |
| `TestInitProject_NameTooLong` | Nome >100 chars → erro |
| `TestInitProject_AlreadyExists` | Segundo init → `ErrProjectExists` |

### Validate

| Teste | O que verifica |
| --- | --- |
| `TestValidate_HasCriticalPending` | Projeto novo tem críticos pendentes, progress=0, não expirado |

### ToggleDelivery

| Teste | O que verifica |
| --- | --- |
| `TestToggleDelivery` | Toggle 1× → true; toggle 2× → false (reversível) |
| `TestToggleDelivery_NotFound` | ID inexistente → `ErrDeliveryNotFound` |

### Task CRUD

| Teste | O que verifica |
| --- | --- |
| `TestAddTask_Success` | Tarefa criada com ID e status `pending` |
| `TestAddTask_EmptyTitle` | Título vazio → erro |
| `TestAddTask_EmptyAssignee` | Responsável vazio → erro |
| `TestListTasks_Filter` | Sem filtro=2; por assignee=1; por status=2 |
| `TestUpdateTaskStatus` | Status atualizado e persistido |
| `TestUpdateTaskStatus_InvalidStatus` | Status inválido → erro |
| `TestUpdateTaskStatus_NotFound` | ID inexistente → `ErrTaskNotFound` |
| `TestRemoveTask` | Tarefa removida, lista vazia |
| `TestRemoveTask_NotFound` | ID inexistente → `ErrTaskNotFound` |

---

## O que NÃO é testado (por decisão de escopo)

| Área | Motivo |
| --- | --- |
| TUI (BubbleTea) | Testes de TUI exigem simulação de terminal — fora do escopo v1 |
| `cmd/` (Cobra) | Integração end-to-end; coberta por teste manual |
| Permissão de disco negada | Difícil simular de forma confiável cross-platform |
