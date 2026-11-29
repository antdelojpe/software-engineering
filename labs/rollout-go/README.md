# Avaliação de rollout em Go

Implemente e teste uma função que classifica o progresso de um rollout. Você vai praticar linguagem de domínio, desenho de interface e TDD com um exemplo de Platform Engineering. O laboratório usa um modelo didático de contagens inspirado em Deployments. Para uma decisão em produção, use as condições e o estado fornecidos pelo controlador do Kubernetes. [Documentação de Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)

## Contrato

`Evaluate` recebe um `Snapshot` com três contagens inteiras. `Desired` é o número esperado de réplicas, `Updated` conta as réplicas da versão desejada e `Available` conta as réplicas disponíveis. Aplique as regras na ordem da tabela.

| Condição | Estado |
| --- | --- |
| Qualquer contagem é negativa | `invalid` |
| As três contagens são zero | `scaled_down` |
| A contagem desejada é zero, mas ainda há réplicas atualizadas ou disponíveis | `progressing` |
| Atualizadas ou disponíveis abaixo da contagem desejada | `progressing` |
| Atualizadas e disponíveis atingem ou excedem a contagem desejada | `ready` |

## Executar

Com Go 1.22 ou superior, rode na raiz do repositório:

```powershell
Set-Location labs/rollout-go
go test -v ./...
```

`rollout.go` contém a solução de referência. `rollout_test.go` testa a função pelo mesmo ponto de entrada que um chamador usaria.

## Exercício de TDD

1. Imagine que o avaliador também precisa saber quantas réplicas **da versão desejada** estão disponíveis. Explique como essa contagem difere de `Available` e escolha um nome para ela.
2. Escreva um caso com duas réplicas desejadas, duas atualizadas e duas disponíveis, mas só uma da versão desejada disponível. O resultado esperado para o novo contrato é `progressing`.
3. Adicione a contagem ao `Snapshot` e confirme que o novo teste falha porque a regra atual devolve `ready`. Atualize os exemplos anteriores com a nova contagem quando aplicável.
4. Implemente a alteração e rode a suíte. Decida como tratar uma contagem negativa ou maior que as contagens que a limitam e expresse essa decisão em testes.
5. Revise o diff. Explique o que a nova interface obriga o chamador a fornecer e o que cada teste protege.
