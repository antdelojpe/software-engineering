# Avaliação de rollout em Go

A ideia é praticar TDD e desenho de interfaces com um avaliador didático de rollout. [Documentação de Deployments do Kubernetes](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)

`Evaluate(Snapshot)` usa `Desired` para réplicas desejadas, `Updated` para réplicas da versão desejada e `Available` para réplicas disponíveis. As regras seguem a ordem da tabela.

| Condição | Estado |
| --- | --- |
| Qualquer contagem negativa | `invalid` |
| Todas as contagens iguais a zero | `scaled_down` |
| Contagem desejada igual a zero com réplicas atualizadas ou disponíveis | `progressing` |
| Atualizadas ou disponíveis abaixo da contagem desejada | `progressing` |
| Atualizadas e disponíveis atingem ou excedem a contagem desejada | `ready` |

## Executar

Rode os comandos abaixo na raiz do repositório com Go 1.22 ou superior.

```powershell
Set-Location labs/rollout-go
go test -v ./...
```

## Exercício

Escreva um teste com duas réplicas desejadas, duas atualizadas e duas disponíveis, das quais só uma está disponível na versão desejada. O resultado esperado é `progressing`. Confirme a falha, adapte o contrato e rode a suíte.
