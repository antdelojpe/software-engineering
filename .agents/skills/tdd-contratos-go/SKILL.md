---
name: tdd-contratos-go
description: Implementa ou ensina TDD para mudanças de comportamento em Go, com testes pelo contrato público e ciclos curtos de feedback. Use em laboratórios, módulos de plataforma ou componentes Go do OpenTelemetry Collector.
---

# TDD para contratos em Go

1. Identifique o ponto de entrada público, o `go.mod` do componente e a convenção de testes do projeto. Em repositórios com vários módulos, comece pelo módulo afetado.
2. Escolha o menor cenário que demonstra a mudança. Escreva o teste pelo contrato público seguindo o estilo existente. Se o novo contrato exigir um tipo ou parâmetro, introduza a assinatura mínima para observar a falha de comportamento.
3. Rode o teste e confira se falhou pelo resultado esperado. Se falhar por dependência, compilação ou ambiente, resolva ou registre a causa antes de usar essa execução como evidência de TDD.
4. Implemente o comportamento, rode o teste direcionado e depois `go test ./...` no módulo, ou o comando equivalente do projeto. Refatore com a suíte verde quando houver uma simplificação concreta.
5. Relate o comportamento verificado, os comandos executados e os resultados observados.

No laboratório de rollout, duas réplicas atualizadas e duas disponíveis podem vir de conjuntos diferentes. Escreva um cenário em que apenas uma réplica satisfaz os dois critérios e o contrato exige `progressing`. Em um receiver, se o contrato mudar a validação de configuração, teste o erro pelo ponto de entrada usado pelo componente e inclua um caso válido quando essa fronteira estiver em risco.
