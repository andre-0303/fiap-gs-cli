# ADR-002 — Framework CLI: Cobra

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

O sistema é uma CLI com subcomandos hierárquicos (`task add`, `task list`, `task update`). Necessita de geração automática de `--help`, parsing de flags e subcomandos aninhados.

## Opções Consideradas

| Opção | Motivo de rejeição |
| --- | --- |
| `flag` (stdlib) | Sem suporte nativo a subcomandos, sem `--help` automático |
| `urfave/cli` | Funcional, mas Cobra é padrão de fato para CLIs Go complexas |
| `kong` | Menos maturidade de comunidade, menos exemplos e tooling |
| **Cobra** | Selecionado |

## Decisão

Usar [Cobra](https://github.com/spf13/cobra) como framework CLI.

## Justificativa

- Padrão de mercado — usado em `kubectl`, `hugo`, `gh` e centenas de CLIs Go
- Suporte nativo a subcomandos aninhados (`fiap-gs task add`)
- Geração automática de `--help` em todos os níveis sem código adicional
- Integração direta com `viper` se configuração global for necessária no futuro
- Documentação extensa, comunidade ativa, baixo risco de abandono

## Consequências

### Positivas
- Estrutura de comandos escalável — adicionar `fiap-gs challenge init` no futuro é trivial
- `--help` consistente sem esforço manual
- Parsing de flags com tipos e validação embutidos

### Negativas
- Mais boilerplate que `flag` puro para comandos simples (aceitável dado crescimento planejado)
- Dependência externa (única em `cmd/` — risco baixo)
