---
name: desenvolver-plataforma
description: Conduz o desenvolvimento de uma capacidade de Platform Engineering da descoberta à validação. Use para planejar ou implementar uma mudança de autosserviço, Kubernetes, CI/CD ou observabilidade com contratos explícitos, feedback rápido e revisão de impacto operacional.
---

# Desenvolver capacidades de plataforma

Use o fluxo completo para entregar uma capacidade ou mudança de plataforma. Para pedidos limitados a diagnóstico, planejamento, implementação ou revisão, execute a parte solicitada e use as demais etapas para localizar dependências relevantes.

1. **Entenda quem usa a plataforma.** Identifique a tarefa que a pessoa precisa concluir, o caminho atual e o resultado observável esperado. Leia os contratos, exemplos e testes do repositório. Quando houver decisão de comportamento em aberto, use a [descoberta de requisitos](../grill-me-platform/SKILL.md). Registre a decisão em critérios de aceitação proporcionais à mudança.
2. **Alinhe a linguagem e o contrato.** Use a [linguagem de domínio](../linguagem-de-dominio/SKILL.md) quando os termos afetarem a interpretação de campos, estados ou sinais. Identifique os chamadores e especifique entradas, saídas, falhas observáveis e compatibilidade aplicável. Use [revisão de design](../revisar-design-plataforma/SKILL.md) para interfaces novas ou alteradas. Encapsule a lógica em uma interface pequena e deixe explícitas as decisões que a pessoa responsável precisa tomar sobre o contrato.
3. **Implemente uma fatia verificável.** Escolha o menor comportamento completo que a pessoa consiga exercitar pelo fluxo normal. Reutilize componentes do projeto. Para mudanças de comportamento em Go, use [TDD pelo contrato](../tdd-contratos-go/SKILL.md). Em configuração, templates e pipelines, aplique o mesmo ciclo curto com o renderizador, validador ou ambiente de teste adotado pelo projeto.
4. **Verifique o fluxo e a operação.** Rode as verificações relevantes no escopo afetado e cubra o caminho normal e a falha de maior impacto. Se a operação puder ser repetida ou interrompida, verifique o estado resultante e a recuperação. Se a mudança afetar implantação, registre o sinal que permite decidir entre continuar, interromper ou reverter e onde observá-lo. Separe resultados verificados localmente de hipóteses sobre o ambiente de execução.
5. **Entregue para revisão.** Resuma a capacidade entregue, a decisão de interface mais relevante, quem é afetado e os comandos com seus resultados. Quando houver migração ou mudança operacional, inclua como verificar e recuperar. Para um pedido de planejamento, entregue esses pontos como critérios e verificações a executar.

## Referências por domínio

Consulte as referências pertinentes à capacidade em questão. Quando uma mudança atravessar domínios, verifique o contrato no ponto de integração.

| Domínio | Referência |
| --- | --- |
| Deployments, manifestos e rollouts | [Kubernetes](references/kubernetes.md) |
| Receivers, pipelines e sinais | [OpenTelemetry](references/opentelemetry.md) |
| Templates, catálogo e provisionamento | [Backstage e autosserviço](references/backstage.md) |

Os fundamentos de descoberta, linguagem comum, TDD, módulos profundos e responsabilidade pelo design estão nas [notas da palestra de Matt Pocock](../../../notas/engenharia-assistida-por-ia.md).
