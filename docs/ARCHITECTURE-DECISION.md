# Decisão de arquitetura — ErnestoNet

## Estado desta decisão

Este documento substitui a proposta inicial centrada somente no Mercado Pago. O desenho atual mantém o backend local no MikroTik e suporta dois adaptadores de pagamento: Mercado Pago e InfinitePay Checkout Integrado.

## Decisões atuais

- E50UG / RouterOS 7.20.8, Container ARMv5.
- Portal, backend Go, cadastro, estado e credenciais cifradas dentro do roteador; sem VPS ou banco de aplicação externo.
- NAND interna para runtime e estado por requisito; USB somente backup, apesar da recomendação MikroTik por armazenamento externo. A implantação depende de medição física de espaço.
- Plano padrão R$ 15,00 por 24 horas corridas, até três MACs persistentes e três sessões simultâneas por conta.
- Cadastro por nome, telefone, e-mail e senha.
- Janela temporária de 10 minutos por MAC para acessar o portal e concluir o pagamento; não é degustação nem plano gratuito.
- Pagamento pendente ou não confirmado nunca libera acesso.
- Mercado Pago é consultado pela API server-side, com validação de referência, valor e moeda.
- InfinitePay cria link de checkout; o webhook não tem assinatura e é confirmado no `/payment_check` antes de provisionar. O retorno do comprador também pode confirmar.
- Cada provedor tem adaptador próprio. Não há promessa de compatibilidade universal com qualquer gateway.
- Painel administrativo lista cadastro e sessões reais; nome de aparelho vem do cliente ou hostname DHCP. Sem informação, exibe “Não identificado pelo roteador”.
- O listener público InfinitePay fica isolado em HTTPS TCP/8444 e não expõe APIs gerais ou painel administrativo.

## Limitações aceitas

- InfinitePay Checkout não oferece sandbox; exige transação real baixa para homologar.
- Cartão permanece habilitado no InfinitePay Checkout mesmo com Pix habilitado.
- CGNAT impede webhook de entrada; a confirmação então depende do retorno do comprador ao portal.
- InfinitePay não oferece endpoint de estorno documentado para reconciliação automática confiável; avisos unsigned são sinalizados para revisão manual.
- Nenhum CI substitui teste de rede, certificado, Container, NAND, Hotspot e backup no E50UG físico.

## Critério de produção

Todos os testes físicos e de aceitação devem passar antes de liberar clientes ou pagamentos reais. O PR deve permanecer draft até a homologação.
