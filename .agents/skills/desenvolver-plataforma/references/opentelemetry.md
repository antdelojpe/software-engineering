# OpenTelemetry

- Identifique o componente, o sinal e o consumidor. Para um receiver, leia a configuração, o ponto de criação do componente e os testes do módulo. Preserve nomes e semântica que dashboards, alertas e pipelines já consumam ou descreva a migração.
- Comece por uma entrada pequena e verifique a saída pelo contrato do componente. Para um SQL receiver, avalie a diferença entre uma consulta sem linhas e uma consulta com erro. Verifique os atributos e o tipo de sinal quando fizerem parte do comportamento pedido.
- Se alterar a configuração ou o encadeamento de componentes, valide a configuração e exercite o pipeline relevante com dados locais de teste. Em mudanças de atributo, confira cardinalidade e exposição de dados conforme o uso real do sinal.
