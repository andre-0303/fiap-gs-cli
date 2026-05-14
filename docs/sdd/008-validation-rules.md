# Regras de Validação

## VR-01 — Inicialização de Projeto

| Regra | Comportamento |
| --- | --- |
| Nome vazio | Erro: `"Nome do projeto não pode ser vazio."` |
| Nome > 100 caracteres | Erro: `"Nome muito longo. Máximo: 100 caracteres."` |
| `gs-project.json` já existe | Erro: projeto existente, não sobrescrever |
| Deadline inválida (formato) | Erro: `"Formato de data inválido. Use YYYY-MM-DD."` |
| Deadline no passado | Aviso: `"Deadline informada já passou. Continuar mesmo assim? (s/N)"` |

---

## VR-02 — Checklist de Entregas

| Regra | Comportamento |
| --- | --- |
| Item marcado como concluído | `completed: true`, progresso recalculado imediatamente |
| Item revertido | `completed: false`, progresso recalculado |
| Item `critical: true` não concluído | Aparece como `⚠ CRÍTICO` no `validate` |
| Progresso geral | `(itens concluídos / total de itens) * 100`, arredondado para inteiro |
| Progresso por categoria | Calculado separadamente por valor de `category` |

---

## VR-03 — Tarefas

| Regra | Comportamento |
| --- | --- |
| Título vazio | Erro: `"Título da tarefa não pode ser vazio."` |
| Responsável vazio | Erro: `"Responsável não pode ser vazio."` |
| Prazo inválido (formato) | Erro: `"Formato de data inválido. Use YYYY-MM-DD."` |
| ID inexistente em update/remove | Erro: `"Tarefa '<id>' não encontrada."` |
| Status inválido em update | Erro: `"Status inválido. Use: pending, in_progress, done."` |

---

## VR-04 — Validação de Pendências (`fiap-gs validate`)

### Classificação de alertas

| Condição | Classificação |
| --- | --- |
| `critical: true` e `completed: false` | `⚠ CRÍTICO` |
| `critical: false` e `completed: false` | `ℹ PENDENTE` |
| Todos os itens `critical: true` concluídos | `✓ Nenhum bloqueador encontrado` |

### Countdown de deadline

| Condição | Exibição |
| --- | --- |
| > 48 horas restantes | `"X dias, Y horas restantes"` |
| ≤ 48 horas restantes | `"⚠ Menos de 48h! X horas restantes"` |
| Deadline passada | `"✗ Deadline encerrado há X horas."` |

---

## VR-05 — Persistência e Integridade do JSON

| Regra | Comportamento |
| --- | --- |
| Arquivo ausente | Erro descritivo + instrução de `init` |
| JSON malformado | Erro: `"Arquivo gs-project.json corrompido. Execute 'fiap-gs init' para recriar."` |
| Campo obrigatório ausente no JSON | Erro com nome do campo faltante |
| Escrita com falha (disco cheio, permissão) | Erro: `"Não foi possível salvar o projeto. Verifique permissões do diretório."` |

---

## VR-06 — Itens Padrão do Checklist

Criados automaticamente no `init`. Campos `critical` definidos conforme abaixo:

### Categoria: Pitch

| Item | Critical |
| --- | --- |
| Business Model Canvas | `true` |
| Slides de apresentação | `true` |
| Script do pitch (2 min) | `false` |
| Vídeo de demonstração | `false` |

### Categoria: Modelagem

| Item | Critical |
| --- | --- |
| Diagrama de arquitetura | `true` |
| Diagrama ER / modelo de dados | `true` |
| Documentação técnica | `false` |

### Categoria: Figma

| Item | Critical |
| --- | --- |
| Protótipo navegável (fluxo principal) | `true` |
| Telas de onboarding | `false` |
| README do repositório | `false` |
