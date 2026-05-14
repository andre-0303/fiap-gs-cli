# Data Model

## Contexto

Ferramenta local-first, single-user. Não existe entidade "aluno" persistida — o usuário é implicitamente quem executa os comandos na máquina local. O estado completo vive em um único arquivo `gs-project.json`.

---

## Entidades

### Project

Raiz do estado. Um projeto por arquivo `gs-project.json`.

```json
{
  "name": "Projeto IoT",
  "type": "GS1",
  "semester": "2025.1",
  "deadline": "2025-06-15T23:59:00Z",
  "created_at": "2025-06-09T10:00:00Z"
}
```

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `name` | `string` | Nome do projeto |
| `type` | `enum` | `GS1` \| `GS2` \| `Challenge` — para expansão futura |
| `semester` | `string` | Ex: `2025.1`, `2025.2` |
| `deadline` | `datetime` | Data/hora limite de entrega |
| `created_at` | `datetime` | Timestamp de criação |

---

### DeliveryItem

Item do checklist de entregas. Pertence a uma categoria. Múltiplos por projeto.

```json
{
  "id": "pitch-bmc",
  "category": "Pitch",
  "title": "Business Model Canvas",
  "completed": false,
  "critical": true
}
```

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `string` | Slug único dentro do projeto |
| `category` | `string` | `Pitch` \| `Modelagem` \| `Figma` |
| `title` | `string` | Descrição do artefato |
| `completed` | `bool` | Status de conclusão |
| `critical` | `bool` | Bloqueador — exibido como alerta na validação |

---

### Task

Tarefa da equipe. Múltiplas por projeto.

```json
{
  "id": "task-001",
  "title": "Criar diagrama ER",
  "assignee": "João",
  "due_date": "2025-06-12",
  "status": "in_progress"
}
```

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `string` | Identificador único |
| `title` | `string` | Descrição da tarefa |
| `assignee` | `string` | Nome do responsável |
| `due_date` | `date` | Prazo da tarefa |
| `status` | `enum` | `pending` \| `in_progress` \| `done` |

---

## Estrutura Completa do JSON

```json
{
  "project": {
    "name": "Projeto IoT",
    "type": "GS1",
    "semester": "2025.1",
    "deadline": "2025-06-15T23:59:00Z",
    "created_at": "2025-06-09T10:00:00Z"
  },
  "deliveries": [
    {
      "id": "pitch-bmc",
      "category": "Pitch",
      "title": "Business Model Canvas",
      "completed": false,
      "critical": true
    },
    {
      "id": "pitch-slides",
      "category": "Pitch",
      "title": "Slides de apresentação",
      "completed": true,
      "critical": false
    }
  ],
  "tasks": [
    {
      "id": "task-001",
      "title": "Criar diagrama ER",
      "assignee": "João",
      "due_date": "2025-06-12",
      "status": "in_progress"
    }
  ]
}
```

---

## Relações

```
Project  1 ──── N  DeliveryItem
Project  1 ──── N  Task
```

---

## Expansão Futura

Campo `type` em `Project` já suporta `GS1`, `GS2` e `Challenge` sem mudança de schema. Para múltiplos projetos no futuro: wrapper array em arquivo de índice (`gs-index.json`) apontando para arquivos de projeto separados por diretório. Não requer refactor do schema atual.
