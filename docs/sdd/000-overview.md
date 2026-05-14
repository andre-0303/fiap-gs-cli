# Overview — FIAP GS Helper

## O que é

**FIAP GS Helper** é uma ferramenta de linha de comando (CLI) desenvolvida para auxiliar alunos da FIAP durante o **Global Solution (GS)** — desafio semestral de uma semana em que equipes devem propor soluções tecnológicas para problemas de impacto global.

A ferramenta centraliza o gerenciamento de tarefas, checklists de entrega e acompanhamento de progresso diretamente no terminal, sem dependência de serviços externos ou conexão com internet.

## Para quem é

Alunos da FIAP — graduação e pós-graduação — que participam do Global Solution, tanto em equipe quanto individualmente.

## Problema

O GS concentra múltiplas entregas interdisciplinares em uma única semana. Cada disciplina exige artefatos específicos (modelagem de dados, protótipos no Figma, pitch, documentação técnica, código-fonte, entre outros), e a sequência de execução raramente é clara para os alunos. O resultado é desorientação, retrabalho e entregas incompletas ou fora de ordem.

Perguntas recorrentes durante o GS:
- "O que precisa ser entregue primeiro?"
- "Quem do grupo está fazendo o quê?"
- "O que ainda está pendente?"

## Solução

FIAP GS Helper resolve isso com quatro funcionalidades centrais:

| Funcionalidade | Descrição |
|---|---|
| **Checklist de entregas** | Lista estruturada de artefatos exigidos por disciplina, com status de conclusão |
| **Gerenciamento de tarefas** | Criação, atribuição e atualização de tarefas para membros da equipe |
| **Progresso da equipe** | Visão consolidada do andamento geral e por membro |
| **Validação de pendências críticas** | Alertas automáticos para bloqueadores ou entregas obrigatórias não iniciadas |

## Stack técnica

| Camada | Tecnologia |
|---|---|
| Linguagem | Go |
| Framework CLI | Cobra |
| Interface interativa | Bubble Tea (TUI) |
| Armazenamento | JSON local (local-first, offline) |

## Princípio de design

Local-first e zero-dependência: a ferramenta funciona completamente offline, armazenando estado em arquivos JSON na máquina do usuário. Não requer autenticação, conta ou servidor.