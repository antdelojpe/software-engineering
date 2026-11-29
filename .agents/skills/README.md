# Catálogo de skills de engenharia assistida por IA

As skills ficam neste diretório junto aos materiais da trilha. Abra o repositório `software-engineering` no Codex e use o nome da skill no pedido. Cada pasta contém um `SKILL.md` com o fluxo e seus critérios de aplicação. [Documentação de skills do Codex](https://learn.chatgpt.com/docs/build-skills)

Para desenvolver uma capacidade de ponta a ponta, comece por [`$desenvolver-plataforma`](desenvolver-plataforma/SKILL.md). Ela aplica as práticas de engenharia ao fluxo completo e consulta as skills abaixo quando o trabalho exige aprofundamento.

| Skill | Quando usar | Exemplo de pedido |
| --- | --- | --- |
| [`$desenvolver-plataforma`](desenvolver-plataforma/SKILL.md) | Planejar, implementar e verificar uma capacidade de plataforma. | Use `$desenvolver-plataforma` para implementar no laboratório a avaliação de prontidão por versão e mostrar os testes. |
| [`$grill-me-platform`](grill-me-platform/SKILL.md) | Há uma decisão de comportamento em aberto. | Use `$grill-me-platform` para definir quando o laboratório deve considerar o rollout pronto. |
| [`$linguagem-de-dominio`](linguagem-de-dominio/SKILL.md) | Os nomes do código e os termos usados pelas pessoas divergem. | Use `$linguagem-de-dominio` para definir réplicas desejadas, atualizadas e disponíveis. |
| [`$tdd-contratos-go`](tdd-contratos-go/SKILL.md) | O comportamento está claro e será implementado ou estudado com testes. | Use `$tdd-contratos-go` para fazer o exercício do rollout, começando pelo teste. |
| [`$revisar-design-plataforma`](revisar-design-plataforma/SKILL.md) | Uma interface ou decisão de arquitetura precisa de revisão. | Use `$revisar-design-plataforma` para avaliar se `Evaluate(Snapshot)` ainda é simples para quem chama. |

## Como manter

Quando um uso real revelar uma lacuna, registre o pedido que a expôs e o resultado esperado. Edite o `SKILL.md` da skill correspondente, repita o pedido e compare o resultado. Inclua o exemplo na revisão quando ajudar a explicar o que mudou. Crie uma nova pasta quando houver um fluxo com um objetivo próprio e uma descrição que permita distingui-lo dos demais.

As [notas de estudo](../../notas/engenharia-assistida-por-ia.md) explicam as práticas. O [laboratório em Go](../../labs/rollout-go/README.md) serve para exercitá-las em um caso reproduzível.
