# Kubernetes

- Identifique o controlador, o objeto que a pessoa consome e a condição usada para decidir que o rollout terminou. Em um Deployment, defina como verificar se o status já reflete a geração desejada e se a disponibilidade se refere à versão esperada.
- Renderize e valide os manifestos com as ferramentas do repositório. Use um ambiente de teste compatível quando o comportamento depender de reconciliação, probes ou políticas do cluster. A renderização verifica a configuração produzida. As condições em execução fornecem a evidência do rollout.
- Para mudanças no caminho de entrega, registre o sinal de interrupção e como voltar à configuração ou versão anterior. Considere migrações de dados e dependências quando interferirem na recuperação.

No laboratório em Go, teste primeiro o caso em que a contagem agregada de disponíveis parece suficiente, mas só parte pertence à versão desejada. Expresse a diferença no contrato do avaliador antes de implementar.
