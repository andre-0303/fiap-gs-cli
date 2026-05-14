# Requisitos do Sistema

## Requisitos Funcionais (RF)

### RF01 — Inicialização de Projeto

O sistema deve permitir criar novo projeto GS via terminal.

**Critérios de aceite:**
- Usuário executa `fiap-gs init "Nome do Projeto"`
- Sistema cria estrutura JSON inicial em disco
- Sistema solicita e persiste deadline do GS
- Sistema popula entregas padrão por categoria (Pitch, Modelagem, Figma)
- RF01.2: Carregar projeto existente por diretório
- RF01.3: Exibir resumo geral (nome, deadline, progresso)

---

### RF02 — Checklist de Entregas

O sistema deve permitir visualizar e gerenciar checklist por categoria.

**Critérios de aceite:**
- Usuário visualiza entregas agrupadas por categoria: **Pitch**, **Modelagem**, **Figma**
- Itens concluídos aparecem marcados visualmente
- Progresso percentual atualiza automaticamente ao marcar/desmarcar item
- RF02.2: Marcar entrega como concluída
- RF02.3: Reverter entrega para pendente
- RF02.4: Identificar entregas críticas (bloqueadoras) com destaque visual

---

### RF03 — Validação de Pendências

O sistema deve identificar pendências críticas antes da entrega.

**Critérios de aceite:**
- Sistema lista todos os itens incompletos
- Sistema diferencia alertas críticos (bloqueadores) de alertas informativos
- Validação funciona 100% sem internet
- RF03.2: Exibir countdown do deadline em dias/horas
- RF03.3: Destacar itens críticos não iniciados com alerta explícito

---

### RF04 — Gerenciamento de Tarefas

O sistema deve permitir gerenciar tarefas da equipe.

- RF04.1: Criar tarefa com título, responsável e prazo
- RF04.2: Atualizar status (pendente / em andamento / concluída)
- RF04.3: Listar tarefas filtradas por membro ou status
- RF04.4: Remover tarefa

---

### RF05 — Persistência

O sistema deve garantir durabilidade dos dados localmente.

**Critérios de aceite:**
- Dados sobrevivem ao encerramento da aplicação
- Estado carregado automaticamente ao iniciar qualquer comando
- RF05.3: Arquivo corrompido ou ausente retorna mensagem clara com instrução de recuperação

---

## Requisitos Não-Funcionais (RNF)

### RNF-001 — Performance
- Qualquer comando responde em **menos de 200ms**

### RNF-002 — Persistência
- Dados persistidos em arquivo JSON local
- Nenhuma operação requer estado em memória entre execuções

### RNF-003 — Offline First
- Toda funcionalidade principal opera sem conexão de rede
- Nenhuma dependência de serviço externo em runtime

### RNF-004 — Portabilidade
- Funciona em Windows, Linux e macOS
- Distribuído como binário único sem instalador

### RNF-005 — Usabilidade
- Mensagens de erro descritivas com sugestão de correção
- `--help` disponível em todos os subcomandos

---

## Restrições

| Restrição | Motivo |
|---|---|
| Sem banco de dados | Complexidade desnecessária para escopo local |
| Sem autenticação | Ferramenta pessoal/equipe, sem multi-tenant |
| Sem servidor | Local-first, zero infraestrutura |
| Go 1.21+ | Mínimo para Cobra e BubbleTea compatíveis |
