# ADR-006 — Criação de Tarefas dentro da TUI

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

Inicialmente, criar tarefas exigia sair da TUI e executar `fiap-gs task add` no terminal. Durante o GS, o aluno está dentro de `fiap-gs start` gerenciando o projeto — forçar saída da TUI para criar uma tarefa quebra o fluxo e aumenta a fricção de uso.

## Decisão

Adicionar formulário inline na tela de Tarefas da TUI. Pressionando `a`, o usuário preenche título, responsável e prazo diretamente no terminal sem sair da interface.

Implementação usa `charmbracelet/bubbles/textinput` — biblioteca de componentes de input para BubbleTea já do mesmo ecossistema Charm.

## Justificativa

- Fluxo zero-interrupção: aluno nunca precisa sair da TUI para gerenciar tarefas
- `bubbles` já era dependência listada no ADR-003; `textinput` é subpacote, não nova lib
- Formulário com 3 campos (título, responsável, prazo) é escopo pequeno e controlável

## Trade-offs documentados

### Custo: complexidade de estado no Model

Formulário inline exige estado adicional no `Model` BubbleTea:

```go
addingTask    bool
formField     int  // campo ativo: 0=título 1=responsável 2=prazo
titleInput    textinput.Model
assigneeInput textinput.Model
dueDateInput  textinput.Model
formErr       string
```

Modelo cresce de ~7 para ~13 campos. Mais estado = mais superfície para bugs de UI (ex: input ativo errado, estado não resetado ao cancelar).

**Mitigação:** reset explícito de todos os campos ao abrir e fechar o form; foco gerenciado por `formField` enum.

### Custo: navegação de teclado mais complexa

Com formulário ativo, as mesmas teclas (`j`, `k`, `esc`) têm comportamento diferente. O `Update` principal precisa rotear mensagens para o handler correto baseado em `addingTask` bool.

**Mitigação:** guard `if m.addingTask` no topo de `updateTasks` — contexto nunca vaza entre os dois modos.

### Custo: `bubbles/textinput` traz nova dependência indireta

`textinput` depende de `github.com/atotto/clipboard` para Ctrl+V/paste. Adiciona binário ligeiramente maior. Sem impacto funcional.

### Benefício

UX significativamente melhor — pesou mais que os custos para público-alvo (alunos em hackathon de 1 semana).

## Consequências

### Positivas

- Criação de tarefas acessível com `a` diretamente na tela de tarefas
- Validação inline com mensagem de erro no campo correto
- Navegação por Tab entre campos é familiar (browser-like)

### Negativas

- `Model` struct mais longo em `model.go`
- `tasks.go` tem dois handlers distintos (`updateTasks` + `updateTaskForm`)
- Testes de form precisam simular sequência de mensagens BubbleTea

## Relação com outros ADRs

Extensão direta de ADR-003 (BubbleTea). Não altera ADR-001 (JSON) nem ADR-005 (síncrono) — `app.AddTask` ainda é chamada síncrona.
