# Reconciliação técnica ErnestoNet — 2026-12-12

## Resultado da revisão
Foram revisadas as duas frentes abertas do repositório:
- Base de continuidade: `feature/routeros-native-pix-foundation`, HEAD `2e1de6e5ed470816d25204e6ea1c67ce7e3a19ce`.
- Implementação ErnestoNet: `feature/ernestonet-device-registry`, HEAD `8888c501fe7c4369e35971e9dfdb393724720759`.
- PR #1: fundação Hotspot Pix de 30 dias e preço editável, draft aberto.
- PR #2: cadastro/conta, identificação de dispositivos e Mercado Pago + InfinitePay, draft aberto, com base na branch foundation.

## Verificação automatizada
Os dois HEADs possuem CI concluído com sucesso:
- Foundation: workflow `local-service-ci`, run 718 / ID `48986650645`.
- ErnestoNet: workflow `local-service-ci`, run 712 / ID `48982379424`.
Em ambos, sintaxe JS, gofmt, testes Go, análise estática, cross-build linux/arm/v5 e construção do arquivo Docker ARMv5 concluíram com sucesso.

Isso valida os passos automatizados do pipeline; não valida instalação, rede, pagamento ou comportamento no E50UG físico.

## Divergência que impede mesclagem automática
A comparação GitHub entre as branches retorna `diverged`: ErnestoNet está 215 commits à frente e 4 commits atrás da foundation. O PR #2 está com conflito (`mergeable=false`, `mergeable_state=dirty`). Portanto, não é seguro mesclar automaticamente nem sobrescrever a branch mais recente.

## Diferenças funcionais confirmadas
### Foundation (regra comercial vigente)
- Plano de R$ 15,00 por 30 dias.
- Preço configurável no painel administrativo e persistido localmente.
- Mercado Pago Pix com confirmação server-side, ledger, renovação e reconciliação.
- Perfil RouterOS `plano-30d`.

### ErnestoNet (recursos adicionais ainda não consolidados na foundation)
- Cadastro completo e painel do cliente.
- Registro de dispositivos com vínculo a conta, MAC/IP e hostname DHCP quando disponível.
- Gestão de clientes, aparelhos, conexões, pagamentos e bloqueio/liberação no painel administrativo.
- Adaptadores Mercado Pago e InfinitePay; seleção do provedor no painel.
- Confirmação InfinitePay via consulta server-side `payment_check`; webhook unsigned não é aceito isoladamente como prova de pagamento.
- Janela de 10 minutos para alcançar o portal/checkout, separada de plano gratuito.

### Incompatibilidades que precisam ser corrigidas antes da consolidação
- A branch ErnestoNet ainda declara 24 horas em README, serviço, descrições de checkout, painel, duração do ledger e perfil padrão `plano-24h`.
- O painel ErnestoNet informa explicitamente que a alteração de preço ainda não está disponível; isso contradiz a exigência de preço administrável em tempo real para novas cobranças.
- A branch foundation tem a regra de 30 dias e preço editável, mas não contém todos os recursos ErnestoNet acima.
- A branch ErnestoNet informa cortesia administrativa de 24 horas para liberar conta vencida; isso deve ser revisado e separado do plano comercial de 30 dias, para não criar concessão não solicitada.

## Plano de integração seguro
1. Manter ambas as branches e PRs intactos até resolver conflitos; não atualizar `main`.
2. Criar uma branch de integração a partir da foundation mais recente.
3. Portar os módulos ErnestoNet por grupos coesos: contas/autenticação; registro de dispositivos e consulta RouterOS; dashboard do cliente; painel administrativo; adaptador InfinitePay e listener isolado.
4. Ao portar, preservar a lógica de preço dinâmico e o ledger de 30 dias da foundation. Cada cobrança deve congelar o valor no momento da criação; alterações administrativas afetam somente novas cobranças.
5. Substituir toda referência comercial de 24 horas por 30 dias, inclusive nomes de perfil, descrição de checkout, validade, ledger, mensagens e documentação. Revisar concessão administrativa separadamente.
6. Executar novamente CI completo e acrescentar testes para: preço alterado com cobrança pendente, identidade pagamento-conta, MAC não identificado, quarto dispositivo, confirmação InfinitePay por consulta, webhook repetido/forjado, CGNAT/retorno ao portal, renovação e estorno.
7. Só depois atualizar PR #2 ou abrir PR de integração. Não mesclar em `main` antes de revisão e homologação física.

## Limites de produção
- Nenhum token, API Key, senha, CPF ou dado de cliente deve ser versionado.
- Mercado Pago e InfinitePay exigem credenciais reais configuradas somente no painel/ambiente seguro.
- InfinitePay Checkout não oferece sandbox; o primeiro teste requer transação real controlada de baixo valor. Não usar pagamentos de clientes para homologação.
- Webhook InfinitePay sem assinatura não autoriza liberação; confirmar sempre pela API do provedor e comparar pedido/valor.
- CGNAT impede webhook de entrada; nesse cenário, o retorno do cliente ao portal deve iniciar confirmação server-side.
- A instalação na NAND permanece condicionada à medição real de espaço, backup e avaliação do risco. A CI não substitui testes no E50UG físico.
- Não declarar produção nem aceitar pagamentos reais antes de concluir os testes de aceitação no equipamento e na rede reais.

## Próxima tarefa de código
Iniciar a branch de integração a partir da foundation atual e portar primeiro o módulo de contas/dispositivos ErnestoNet, preservando a implementação de preço editável e plano de 30 dias. Em seguida portar os adaptadores de pagamento e o painel. Este trabalho deve ser feito em commits pequenos e testáveis, sem merge forçado das branches divergentes.
