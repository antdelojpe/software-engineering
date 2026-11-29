---
name: grill-me-platform
description: Esclarece requisitos ambíguos e define o comportamento esperado de uma mudança de Platform Engineering, Kubernetes, Go ou observabilidade antes de implementar. Use para explorar decisões de escopo, estados e critérios de aceitação com o usuário.
---

# Descoberta de requisitos de plataforma

1. Leia a issue, os contratos, as configurações e os testes pertinentes. Use essas evidências para responder ao que o próprio projeto já define.
2. Formule o conceito em uma frase que identifique quem usa a mudança, qual comportamento espera e como pode observá-lo.
3. Faça uma pergunta por vez sobre a decisão pendente de maior impacto. Apresente uma resposta recomendada com seu efeito. Resolva escolhas reversíveis com uma hipótese explícita quando isso permitir avançar dentro do escopo.
4. Converta as decisões em exemplos com entradas, condições e resultados observáveis. Pare quando estiverem claros o contrato, os critérios de aceitação e as dúvidas que ainda impedem implementação.

Em um rollout, pergunte quando uma réplica da versão anterior deixa de contar para a decisão de prontidão. Em um receiver do Collector, esclareça se o resultado esperado é emissão de métrica ou de log e o que o consumidor observa quando a consulta retorna zero linhas. Em um template do Backstage, confirme quem fornece cada campo e qual resultado indica que a tarefa terminou.

Em modo de descoberta, entregue o conceito, as decisões e os critérios. Quando o pedido incluir implementação, use os exemplos como ponto de partida do trabalho.
