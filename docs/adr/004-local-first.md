# ADR-004 — Abordagem Local-First

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

O sistema precisa decidir onde e como armazenar o estado do projeto. Alunos usam a ferramenta durante o GS — contexto de hackathon de uma semana, possivelmente com internet instável, em máquinas pessoais.

## Opções Consideradas

| Opção | Problemas |
| --- | --- |
| Cloud sync (Firebase, Supabase) | Requer conta, auth, internet constante, infra com custo |
| Híbrido (local + sync opcional) | Complexidade de merge/conflito, escopo v1 inflado |
| **Local-first (sem sync)** | Selecionado |

## Decisão

Toda persistência e funcionalidade operam exclusivamente local. Sem dependência de rede em runtime.

## Justificativa

- **Contexto de uso:** GS é hackathon — aluno foca em entregar, não em configurar infraestrutura
- **Zero fricção de setup:** nenhuma conta, nenhum token, nenhuma variável de ambiente
- **Confiabilidade:** funciona em Wi-Fi de evento, 4G com VPN, avião, qualquer ambiente
- **Privacidade:** dados do projeto nunca saem da máquina do aluno
- **Custo:** zero — sem servidor, sem plano de cloud, sem billing

## Consequências

### Positivas

- Setup em < 30 segundos: download do binário + `fiap-gs init`
- Funciona 100% offline
- Sem dependência de disponibilidade de serviço externo
- Sem dados de alunos em servidores de terceiros

### Negativas

- Sem sync entre membros da equipe — cada membro mantém seu próprio estado (aceitável: v1 foca no aluno individual)
- Dados perdidos se máquina for formatada/perdida (aceitável: GS dura uma semana)
- Colaboração em tempo real impossível (endereçado como feature de v2 se houver demanda)

## Relação com outros ADRs

Decisão local-first reforça ADR-001 (JSON local) e ADR-005 (operações síncronas). Qualquer alteração para cloud sync invalida essas três decisões em conjunto.
