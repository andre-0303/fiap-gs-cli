<p align="center">
  <img src="assets/fiap_gs_helper_logo_v2.png" alt="FIAP GS Helper — Global Solution CLI" width="800" />
</p>

<p align="center">
  Ferramenta CLI <strong>open source</strong> para gerenciar projetos do <strong>Global Solution</strong> da FIAP.<br/>
  Checklist de entregas, tarefas da equipe e validação de pendências críticas — tudo no terminal, offline e sem cadastro.
</p>


---

## O que é

O **FIAP GS Helper** resolve um problema real do GS: em uma semana de desafio, as equipes se perdem entre WhatsApp, Notion e e-mail. Entregas ficam esquecidas, membros desalinhados, e o deadline chega antes da hora.

Esta CLI centraliza tudo:

- ✅ Checklist de entregas por categoria (Pitch, Modelagem, Figma)
- 📋 Gerenciamento de tarefas da equipe com status
- ⚠️ Validação automática de bloqueadores críticos
- ⏳ Countdown do deadline em tempo real
- 🖥️ Interface interativa no terminal (TUI)

---

## Pré-requisitos

Você precisa ter o **Go** instalado na sua máquina.

👉 [Download Go](https://go.dev/dl/) — escolha a versão para Windows, Mac ou Linux e siga o instalador.

Após instalar, confirme abrindo um terminal e rodando:

```bash
go version
# go version go1.21.x ...
```

> **Qual terminal usar no Windows?**
> Use o **Windows Terminal**, **Git Bash** ou **PowerShell 7+**.
> O CMD.exe antigo pode não renderizar a interface corretamente.

---

## Instalação

Abra o terminal e rode os comandos abaixo, um por vez:

```bash
# 1. Clone o repositório
git clone https://github.com/andre-0303/fiap-gs-cli
cd fiap-gs-cli

# 2. Compile e instale o binário
go install .
```

O comando `go install .` compila o projeto e coloca o executável `fiap-gs` numa pasta que já está no PATH do sistema. Depois disso, o comando `fiap-gs` fica disponível em qualquer diretório.

### Resolução de problemas no Windows (Git Bash)

Se aparecer `bash: fiap-gs: command not found` após o install, rode:

```bash
echo 'export PATH="$PATH:/c/Users/SEU_USUARIO/go/bin"' >> ~/.bashrc
source ~/.bashrc
```

Substitua `SEU_USUARIO` pelo seu nome de usuário do Windows. Depois confirme:

```bash
fiap-gs --version
# fiap-gs version v0.1.0
```

---

## Primeiros passos

```bash
# 1. Entre na pasta do seu projeto
cd meu-projeto-gs

# 2. Inicialize o GS Helper
fiap-gs init "Meu projeto exemplo"

# Quando solicitado, informe o deadline no formato YYYY-MM-DD:
# Deadline do GS (YYYY-MM-DD): 2025-06-15

# 3. Abra o painel interativo
fiap-gs start
```

---

## Comandos disponíveis

```
fiap-gs
├── init <nome>      Cria projeto GS no diretório atual
├── start            Abre painel interativo (TUI)
├── validate         Valida pendências críticas e exibe countdown
└── task
    ├── add          Adiciona nova tarefa
    ├── list         Lista tarefas (com filtros opcionais)
    ├── update <id>  Atualiza status de uma tarefa
    └── remove <id>  Remove uma tarefa
```

### Exemplos

```bash
# Ver pendências sem abrir o TUI
fiap-gs validate

# Listar tarefas de um membro da equipe
fiap-gs task list --assignee "João"

# Filtrar só tarefas pendentes
fiap-gs task list --status pending

# Atualizar status de uma tarefa
fiap-gs task update task-001
```

---

## Navegação no painel (TUI)

### Dashboard

| Tecla | Ação |
|-------|------|
| `↑` `↓` ou `j` `k` | Navegar menu |
| `1` `2` `3` | Selecionar opção diretamente |
| `Enter` | Confirmar seleção |
| `q` | Sair |

### Checklist de Entregas

| Tecla | Ação |
|-------|------|
| `←` `→` ou `h` `l` | Trocar categoria (Pitch / Modelagem / Figma) |
| `↑` `↓` ou `j` `k` | Navegar itens |
| `Espaço` ou `Enter` | Marcar / desmarcar item |
| `Esc` | Voltar ao dashboard |

### Tarefas da Equipe

| Tecla | Ação |
|-------|------|
| `↑` `↓` ou `j` `k` | Navegar tarefas |
| `a` | Abrir formulário de nova tarefa |
| `Tab` | Avançar campo no formulário |
| `u` ou `Enter` | Atualizar status da tarefa selecionada |
| `d` | Deletar tarefa |
| `Esc` | Cancelar / voltar |

---

## Onde ficam os dados

O estado do projeto é salvo em `gs-project.json` na pasta onde você rodou `fiap-gs init`. Esse arquivo é **local e offline** — não vai para nenhum servidor.

```
meu-projeto-gs/
└── gs-project.json   ← criado pelo CLI, não vai para o git
```

Cada membro da equipe cria o seu arquivo localmente. O `.gitignore` já está configurado para não commitá-lo.

---

## Desenvolvimento

```bash
# Rodar todos os testes
go test ./...

# Testes com detalhes
go test ./... -v

# Ver percentual de cobertura
go test ./... -cover

# Compilar binário local
go build -o fiap-gs .

# Compilar para Windows (cross-compile a partir de Linux/Mac)
GOOS=windows GOARCH=amd64 go build -o fiap-gs.exe .
```

---

## Stack técnica

| Camada | Tecnologia |
|--------|-----------|
| Linguagem | Go 1.21+ |
| CLI framework | [Cobra](https://github.com/spf13/cobra) |
| TUI | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Estilo TUI | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| Inputs TUI | [Bubbles](https://github.com/charmbracelet/bubbles) |
| Persistência | JSON local (`encoding/json`) |

---

## Estrutura do projeto

```
fiap-gs/
├── cmd/              Comandos CLI (init, start, validate, task)
├── internal/
│   ├── domain/       Entidades e regras de negócio
│   ├── app/          Casos de uso
│   ├── storage/      Leitura/escrita JSON
│   └── tui/          Interface BubbleTea
├── docs/
│   ├── sdd/          Software Design Document (10 arquivos)
│   └── adr/          Architecture Decision Records (6 decisões)
└── go.mod
```

---

## Contribuindo

Este é um projeto **open source** sob licença MIT. Contribuições são bem-vindas!

1. Faça um fork
2. Crie uma branch: `git checkout -b feature/minha-feature`
3. Faça commit: `git commit -m "feat: minha feature"`
4. Abra um Pull Request

---

<div align="center">

**Let's Rock The Future** 🚀

Projeto open-source independente, desenvolvido pela comunidade FIAP.
Não possui vínculo oficial com a instituição FIAP.

FIAP Achievements &nbsp;·&nbsp; © 2026

</div>
