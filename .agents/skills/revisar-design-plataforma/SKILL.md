---
name: revisar-design-plataforma
description: Revisa interfaces, limites de módulos e compatibilidade em mudanças de Platform Engineering, Go, observabilidade ou autosserviço. Use quando o pedido for avaliar um design, ADR ou diff com impacto em chamadores, falhas ou evolução do contrato.
---

# Revisão de design de plataforma

1. Rastreie a interface até os consumidores reais. Considere campos de configuração, estados, eventos e sinais como parte do contrato quando alguém depender deles.
2. Compare o que o chamador precisa saber com o que o módulo pode encapsular. Procure regras de domínio duplicadas em chamadores, parâmetros que expõem detalhes internos e abstrações cuja interface aumenta o trabalho de quem a usa.
3. Revise as transições e falhas relevantes. Para uma operação que pode ser repetida, confira se uma tentativa parcial deixa estado que compromete a próxima. Para alterações de configuração, confira se dados anteriores ainda são aceitos conforme o contrato.
4. Priorize achados com evidência, impacto e cenário reproduzível pelo contrato. Explicite as decisões de design que exigem escolha da pessoa responsável e que evidência ajudaria na escolha.

Em um rollout, procure uma única regra para a precedência dos estados. Em um template de autosserviço, avalie o resultado observável de uma segunda execução após falha parcial. Em observabilidade, rastreie consumidores antes de mudar o nome ou a semântica de um sinal usado em alertas.
