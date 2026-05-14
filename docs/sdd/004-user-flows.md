# User Flows

Comportamento esperado do usuário em cada cenário do sistema.

---

## UF-01 — Criar Projeto (Caminho feliz)

```
Usuário executa: fiap-gs init "Projeto IoT"

→ Sistema verifica: projeto já existe no diretório?
    NÃO → continua
→ Sistema solicita: deadline do GS (ex: 2025-06-15)
→ Usuário informa deadline
→ Sistema cria estrutura JSON com:
    - nome do projeto
    - deadline
    - entregas padrão por categoria (Pitch, Modelagem, Figma)
    - lista de tarefas vazia
→ Sistema exibe: "Projeto 'Projeto IoT' criado com sucesso."
→ Sistema sugere próximo passo: fiap-gs start
```

---

## UF-02 — Projeto já existe (Caminho de erro)

```
Usuário executa: fiap-gs init "Novo Projeto"

→ Sistema detecta: gs-project.json já existe no diretório
→ Sistema exibe erro:
    "Projeto já inicializado neste diretório.
     Use 'fiap-gs start' para abrir, ou delete gs-project.json para reiniciar."
→ Sistema encerra sem sobrescrever dados
```

---

## UF-03 — Primeiro acesso sem projeto

```
Usuário executa: fiap-gs start

→ Sistema verifica: gs-project.json existe?
    NÃO → Sistema exibe:
        "Nenhum projeto encontrado.
         Execute 'fiap-gs init \"Nome do Projeto\"' para começar."
    → Sistema encerra
→ SIM → carrega projeto e abre menu principal (UF-04)
```

---

## UF-04 — Abrir Menu Principal

```
Usuário executa: fiap-gs start

→ Sistema carrega gs-project.json
→ Sistema exibe dashboard:
    - Nome do projeto
    - Deadline: X dias restantes
    - Progresso geral: XX%
    - Alertas de pendências críticas (se houver)
→ Usuário navega via menu interativo (BubbleTea):
    [1] Checklist de Entregas
    [2] Tarefas da Equipe
    [3] Validar Pendências
    [4] Sair
```

---

## UF-05 — Checklist por Categoria

```
Usuário seleciona: [1] Checklist de Entregas

→ Sistema exibe categorias:
    [Pitch]      ■■■□□  60%
    [Modelagem]  ■□□□□  20%
    [Figma]      □□□□□   0%

→ Usuário seleciona categoria (ex: Pitch)
→ Sistema lista itens da categoria com status:
    [✓] Slide de apresentação
    [✓] Script do pitch (2 min)
    [ ] Vídeo de demonstração
    [ ] ⚠ Business Model Canvas  ← crítico

→ Usuário seleciona item
→ Usuário marca como concluído / reverte para pendente
→ Sistema recalcula progresso da categoria e geral
→ Sistema persiste estado em JSON
→ UI atualiza percentuais na tela
```

---

## UF-06 — Validar Pendências Críticas

```
Usuário seleciona: [3] Validar Pendências
OU executa: fiap-gs validate

→ Sistema analisa todos os itens do checklist
→ Sistema separa:
    ⚠ CRÍTICOS (bloqueadores — obrigatórios e não iniciados):
        - Business Model Canvas
        - Diagrama de arquitetura
    ℹ PENDENTES (não críticos):
        - Vídeo de demonstração
        - README do repositório

→ Sistema exibe countdown:
    "3 dias, 14 horas até o deadline."

→ Se nenhuma pendência crítica: exibe "Nenhum bloqueador encontrado."
→ Validação funciona 100% offline
```

---

## UF-07 — Gerenciar Tarefas

```
Usuário seleciona: [2] Tarefas da Equipe

→ Sistema lista tarefas existentes:
    [ ] João  — Modelagem ER       (prazo: amanhã)  ← pendente
    [→] Maria — Protótipo Figma    (prazo: hoje)    ← em andamento
    [✓] Pedro — Setup repositório  (concluída)

→ Usuário pode:
    [A] Adicionar nova tarefa
    [E] Editar status de tarefa existente
    [R] Remover tarefa

--- Adicionar tarefa ---
→ Sistema solicita: título, responsável, prazo
→ Usuário preenche
→ Sistema adiciona tarefa com status "pendente"
→ Sistema persiste JSON

--- Editar status ---
→ Usuário seleciona tarefa
→ Sistema exibe opções: pendente / em andamento / concluída
→ Usuário seleciona novo status
→ Sistema atualiza e persiste
```

---

## UF-08 — Arquivo corrompido ou ausente

```
Usuário executa qualquer comando

→ Sistema tenta carregar gs-project.json
→ Arquivo não encontrado OU JSON inválido

→ Sistema exibe:
    "Erro: não foi possível carregar o projeto.
     Arquivo 'gs-project.json' ausente ou corrompido.
     Execute 'fiap-gs init' para criar um novo projeto."

→ Sistema encerra sem panic
```
