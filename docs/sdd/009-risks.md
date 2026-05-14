# Riscos

## Riscos Técnicos

| ID | Risco | Probabilidade | Impacto | Mitigação |
| --- | --- | --- | --- | --- |
| RT-01 | JSON corrompido por encerramento abrupto (kill, crash) | Média | Alto | Escrever em arquivo temporário + rename atômico (`os.Rename`) |
| RT-02 | Parsing de deadline falha em fusos diferentes | Média | Médio | Armazenar sempre em UTC (ISO 8601), converter para local só no output |
| RT-03 | Binário não funciona em Windows por separador de path (`\` vs `/`) | Baixa | Alto | Usar `filepath.Join` em todos os caminhos, nunca string literal |
| RT-04 | BubbleTea não renderiza corretamente em terminais limitados (CMD básico) | Média | Médio | Detectar capacidade do terminal + fallback para output simples sem TUI |
| RT-05 | Permissão de escrita negada no diretório do projeto | Baixa | Médio | Verificar permissão antes de criar arquivo, retornar erro descritivo |

---

## Riscos de Produto

| ID | Risco | Probabilidade | Impacto | Mitigação |
| --- | --- | --- | --- | --- |
| RP-01 | Alunos não adotam CLI — preferem Notion/Trello | Alta | Alto | Diferencial: validação automática de bloqueadores + countdown que ferramentas genéricas não têm |
| RP-02 | Categorias padrão não cobrem todas as disciplinas do GS atual | Média | Médio | Permitir categorias customizadas via flag em `init` |
| RP-03 | Itens críticos padrão não refletem o GS atual da FIAP | Média | Alto | Checklist default versionado e atualizável via JSON externo sem recompilar |
| RP-04 | Expansão para GS2/Challenge quebra schema atual | Baixa | Médio | Campo `type` já presente no schema — nenhuma mudança estrutural necessária |

---

## Riscos de Escopo

| ID | Risco | Probabilidade | Impacto | Mitigação |
| --- | --- | --- | --- | --- |
| RE-01 | Escopo cresce para sincronização entre membros da equipe | Alta | Alto | Decisão ADR-004: local-first. Sync é feature de v2, não v1 |
| RE-02 | Pressão para adicionar autenticação/conta FIAP | Baixa | Alto | Fora de escopo v1. Registrar como decisão explícita no ADR |

---

## Riscos Mitigados por Decisões de Arquitetura

| Risco | Decisão | Referência |
| --- | --- | --- |
| Complexidade de setup | Binário único, sem instalador | ADR-002 (Cobra) |
| Dependência de internet | Local-first, JSON local | ADR-004 |
| Conflito de dados em equipe | Sem sync, single-user por máquina | ADR-005 |
| Vendor lock-in de storage | JSON puro, sem ORM | ADR-001 |
