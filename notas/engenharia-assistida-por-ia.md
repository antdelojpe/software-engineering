# Engenharia de software assistida por IA

Na palestra *Software Fundamentals Matter More Than Ever*, Matt Pocock relaciona a eficácia dos agentes à facilidade de entender, testar e modificar o código. O laboratório desta trilha aplica essas ideias a uma decisão de Platform Engineering. [Palestra e transcrição no AI Engineer](https://ai.engineer/talks/v4F1gFy-hqg-software-fundamentals-for-ai-coding)

## Estrutura da palestra

| Tempo | Tema |
| --- | --- |
| 0:19 | Gerar código rapidamente pode acumular complexidade e encarecer mudanças futuras. |
| 4:41 | Estabelecer um entendimento compartilhado do design com perguntas antes de transformar a ideia em plano ou issues. |
| 6:49 | Construir uma linguagem de domínio comum para pessoas, agentes e código. |
| 8:57 | Dar feedback frequente com verificações e TDD. Usar módulos com interfaces simples para facilitar testes de comportamento. |
| 13:05 | Manter a responsabilidade pelo design e pelas interfaces, com delegação seletiva da implementação. |

## Fundamentos

| Prática | Aplicação no laboratório |
| --- | --- |
| **Design Concept** | Escreva com suas palavras o comportamento desejado. O avaliador recebe um retrato do rollout e devolve um estado que o chamador pode usar em uma decisão. |
| **Grill Me** | Peça ao agente que investigue ambiguidades em sequência. Se as réplicas estão disponíveis, mas pertencem a uma versão anterior, qual deve ser o estado? Registre a decisão junto ao exemplo. |
| **Ubiquitous Language** | Use o mesmo vocabulário na tarefa, no código e nos testes. `Updated` conta as réplicas da versão desejada. `Available` conta as réplicas disponíveis. |
| **Feedback Loops** | Divida o trabalho em mudanças de comportamento verificáveis e rode os testes após cada mudança. Leia a saída e use-a para escolher o próximo passo. |
| **TDD** | Escreva um teste pelo contrato público, veja-o falhar pelo motivo esperado, implemente o comportamento e refatore com os testes verdes. |
| **Deep Modules** | Ofereça uma interface pequena para uma decisão com várias regras. `Evaluate(Snapshot)` reúne validação e precedência atrás de um único ponto de entrada. |
| **Strategic Ownership** | Assuma as decisões sobre o contrato, o vocabulário, os limites do módulo e a aceitação do resultado. Delegue ao agente tarefas de implementação com critérios verificáveis. |

## Fluxo de trabalho com agentes

Use [`$desenvolver-plataforma`](../.agents/skills/desenvolver-plataforma/SKILL.md) para aplicar os fundamentos da descoberta à entrega. O [catálogo de skills](../.agents/skills/README.md) também permite trabalhar cada prática separadamente.

1. Peça ao agente que leia o código e os testes relevantes e descreva o comportamento atual com referências a arquivos.
2. Defina o resultado em uma frase. Use perguntas do tipo *Grill Me* para resolver ambiguidades que mudam o contrato. Registre exemplos de sucesso, estado intermediário e entrada inválida.
3. Decida a interface junto com quem vai usá-la. Escolha o primeiro comportamento que pode ser exercitado de ponta a ponta pelo chamador.
4. Peça um teste para esse comportamento, confira a falha e implemente o suficiente para fazê-lo passar. Repita com o próximo cenário.
5. Revise o diff e rode a suíte. Explique a mudança, a decisão de design mais importante e a validação realizada na descrição do PR.

### Exemplo de pedido ao agente

> Leia o contrato de `Evaluate` e os testes do laboratório. Aponte uma ambiguidade de comportamento e proponha dois exemplos que ajudem a decidir. Depois da decisão, implemente um comportamento por vez e mostre o resultado dos testes e o diff para revisão.

## Checklist de revisão

- [ ] Consigo explicar a entrada, a saída e a ordem das regras.
- [ ] Os nomes usados na tarefa, no código e nos testes se referem aos mesmos conceitos.
- [ ] Os testes exercitam o contrato público e cobrem os casos de fronteira da mudança.
- [ ] Cada mudança do diff atende ao objetivo e mantém o comportamento esperado pelos chamadores.
- [ ] Rodei as verificações relevantes e registrei os resultados que o revisor precisa conhecer.
