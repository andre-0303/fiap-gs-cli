# ADR-005 — Modelo de Execução: Síncrono

**Status:** Aceito
**Data:** 2026-06

---

## Contexto

Operações do CLI precisam ler e escrever o arquivo `gs-project.json`. A decisão é se essas operações devem ser síncronas (bloqueantes) ou assíncronas (goroutines, channels).

## Opções Consideradas

| Opção | Análise |
| --- | --- |
| Assíncrono (goroutines + channels) | Concorrência sem benefício real — uma operação por execução do CLI |
| Misto (I/O async, lógica sync) | Overhead de coordenação sem ganho mensurável |
| **Síncrono** | Selecionado |

## Decisão

Todas as operações — leitura, processamento e escrita do JSON — são executadas de forma síncrona e bloqueante.

## Justificativa

- **Modelo de execução do CLI:** cada invocação do binário executa uma operação e termina. Não há servidor rodando, não há requisições concorrentes
- **Dataset pequeno:** `gs-project.json` < 50KB — leitura/escrita em < 5ms, abaixo do threshold humano perceptível
- **Arquivo único:** concorrência entre goroutines numa única thread de escrita JSON não agrega valor
- **Meta de performance:** RNF-001 exige < 200ms — operações síncronas ficam abaixo de 10ms sem otimização
- **Complexidade desnecessária:** goroutines introduzem race conditions, necessidade de `sync.Mutex` e testes mais complexos sem benefício

## Consequências

### Positivas

- Código linear, fácil de ler e debugar
- Sem race conditions no acesso ao arquivo
- Sem goroutine leaks
- Testes unitários simples (sem `sync`, sem `WaitGroup`)

### Negativas

- Operações de I/O bloqueiam a goroutine principal (aceitável: operação única por execução)
- Sem paralelismo para múltiplos projetos (não existe em v1)

## Nota para v2

Se o sistema evoluir para processar múltiplos projetos em batch ou sincronizar com cloud, essa decisão deve ser revisitada. O isolamento da camada `storage/` (ADR-001) facilita essa refatoração sem afetar `domain/` ou `app/`.
