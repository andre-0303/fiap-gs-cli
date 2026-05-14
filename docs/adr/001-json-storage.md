# ADR-001 — Persistência em JSON Local

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

O sistema precisa persistir estado entre execuções do CLI (projeto, checklist, tarefas). A ferramenta é local-first, single-user, sem servidor. Dados não ultrapassam ~50KB por projeto.

## Opções Consideradas

| Opção | Motivo de rejeição |
| --- | --- |
| PostgreSQL | Requer servidor, setup, credenciais — inaceitável para tool local |
| SQLite | Dependência nativa (CGO), complica cross-compile para Windows/Linux/macOS |
| JSON local | Zero dependência, cross-compile limpo com `encoding/json` da stdlib |

## Decisão

Persistir estado em arquivo único `gs-project.json` no diretório do projeto, usando `encoding/json` da stdlib do Go.

## Justificativa

- Volume de dados pequeno — JSON é suficiente sem overhead de query planner
- Zero CGO — SQLite exige CGO, inviabiliza binário único cross-platform limpo
- Legível por humanos — aluno pode inspecionar/editar o arquivo se necessário
- Nenhum processo externo necessário — sem `pg_ctl`, sem `sqlite3` instalado
- Sem setup — `fiap-gs init` cria o arquivo na hora

## Consequências

### Positivas

- Binário único sem dependências nativas
- Portabilidade total (Windows, Linux, macOS)
- Onboarding instantâneo para novos contribuidores
- Estado inspecionável sem ferramentas especiais

### Negativas

- Sem controle de concorrência — acesso simultâneo de dois processos pode corromper o arquivo (aceitável: ferramenta single-user)
- Sem queries — progresso e filtros calculados em memória (aceitável: dataset < 100 itens)
- Escalabilidade limitada — inadequado se produto crescer para multi-projeto/multi-usuário (endereçado no data model com campo `type` e índice externo para v2)
