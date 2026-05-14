# ADR-003 — Interface Interativa: Bubble Tea

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

O sistema precisa de interface interativa no terminal para navegação no checklist e dashboard. Output estático via `fmt.Println` não suporta navegação por teclado, seleção de itens ou atualização de estado em tempo real.

## Opções Consideradas

| Opção | Motivo de rejeição |
| --- | --- |
| `fmt.Println` puro | Sem interatividade — usuário não consegue navegar por itens |
| `tview` | API imperativa, estado mutável, difícil de testar |
| `termui` | Focado em dashboards/gráficos, não em formulários e listas |
| **Bubble Tea** | Selecionado |

## Decisão

Usar [Bubble Tea](https://github.com/charmbracelet/bubbletea) com [Lip Gloss](https://github.com/charmbracelet/lipgloss) para estilização.

## Justificativa

- Arquitetura Elm (Model / Update / View) — estado previsível, fácil de raciocinar
- Da mesma suite Charm que Lip Gloss — estilização e layout coesos sem glue code
- Cada tela (dashboard, checklist, tarefas) é um `Model` independente e composável
- Amplamente adotado no ecosistema Go TUI — maturidade comprovada
- Fallback natural: comandos como `validate` funcionam sem TUI (output `fmt`) quando terminal não suporta

## Consequências

### Positivas

- UX rica: navegação por teclado, progresso visual, highlight de críticos
- Estado da UI separado do domínio — testável em isolamento
- Composição de telas sem acoplamento

### Negativas

- Curva de aprendizado do modelo Elm para devs não familiarizados
- Testes de TUI são mais complexos (requerem simulação de mensagens)
- Terminais muito limitados (CMD sem VT100) podem não renderizar corretamente — requer fallback
