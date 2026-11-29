---
name: linguagem-de-dominio
description: Alinha termos de domínio entre issues, código, configuração, documentação e testes de Platform Engineering ou observabilidade. Use para criar um glossário ou resolver termos concorrentes que mudam o contrato.
---

# Linguagem de domínio

1. Colete os termos usados nos contratos, nomes públicos e documentação pertinente. Identifique diferenças que possam mudar a implementação ou a leitura de um teste.
2. Defina cada termo necessário usando a perspectiva de quem consome a API, a configuração ou a telemetria. Vincule a definição ao campo ou à fonte que a sustenta.
3. Considere a compatibilidade antes de sugerir renomear um campo público. Quando houver um contrato estabelecido, alinhe a explicação e os exemplos à nomenclatura dele.
4. Entregue um glossário curto com termo, definição e exemplo verificável. Ao aplicar as decisões no repositório, atualize os pontos afetados e reutilize o glossário existente quando houver um.

No laboratório de rollout, `Updated` conta réplicas na versão desejada e `Available` conta réplicas disponíveis. Para afirmar que uma réplica satisfaz os dois critérios, use a contagem da interseção. Em OpenTelemetry, preserve os termos do componente e das convenções adotadas pelo projeto ao descrever atributos, sinais e pipelines.
