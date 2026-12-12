# ErnestoNet — Hotspot de pagamentos para MikroTik hEX Refresh (E50UG)

Projeto de portal cativo e gestão de acesso para MikroTik E50UG / RouterOS 7. Portal, backend, cadastro e estado ficam no próprio roteador; não usa VPS nem banco de aplicação externo. O USB fica reservado exclusivamente para backup.

**Estado atual: código em integração e ainda não homologado no E50UG físico. Não aceitar pagamentos reais de clientes até concluir a homologação.**

## Requisitos

- Serviço local em Container ARMv5 no E50UG.
- Root-dir, dados e certificados na NAND interna por requisito do projeto; USB somente para backup. A instalação na NAND é exceção à recomendação MikroTik e depende de margem livre segura.
- Plano padrão R$ 15,00 por 24 horas corridas.
- Até três dispositivos persistentes por conta, identificados pelo MAC observado no RouterOS, e até três sessões simultâneas.
- Sem limite artificial de velocidade ou franquia de dados imposto pelo projeto.
- Cadastro obrigatório com nome completo, telefone, e-mail e senha.
- Janela temporária de 10 minutos por MAC para abrir o portal e concluir pagamento. Não é degustação, plano gratuito nem acesso pago.
- Acesso normal liberado somente após confirmação server-side do provedor de pagamento.
- Mercado Pago Pix e InfinitePay Checkout Integrado implementados como provedores selecionáveis no painel. Outros gateways precisam de adaptador próprio.

## Pagamentos e segurança

**Mercado Pago:** cria cobrança Pix, exibe QR/copia e cola e consulta o status diretamente no servidor, validando ID, referência, valor e moeda.

**InfinitePay:** cria link de Checkout, recebe retorno do comprador e webhook HTTPS isolado na porta 8444. Como o webhook não possui assinatura, o backend consulta o endpoint oficial `/payment_check` e valida a referência e o valor original antes de liberar. O Checkout Integrado não oferece sandbox e não permite desligar totalmente cartão; o primeiro teste exige transação real de baixo valor. Se a operadora estiver sob CGNAT, o webhook de entrada não alcança o roteador; nesse caso, o comprador precisa retornar ao portal após pagar para confirmar a transação.

Nenhum browser, QR ou webhook isolado pode declarar pagamento aprovado. Se o servidor não conseguir confirmar, o acesso permanece bloqueado. Notificações de estorno InfinitePay são sinalizadas para revisão administrativa porque o provedor não oferece consulta de estorno documentada que permita distinguir automaticamente estorno de pagamento pendente.

## Identificação de dispositivos

O painel administrativo relaciona sessão ativa com nome completo, telefone e e-mail da conta, MAC e IP observados no RouterOS, hostname DHCP quando fornecido e tempo conectado. O cliente pode escolher um nome para o aparelho. Se o RouterOS não fornecer hostname e o cliente não tiver nomeado o dispositivo, a interface mostra “Não identificado pelo roteador”; não inventa marca, modelo ou proprietário.

## Estado técnico

O serviço Go ARMv5 mantém ledger de créditos de 24 horas, renovações, vencimento e provisionamento via RouterOS REST HTTPS. Credenciais de pagamento e senhas ficam cifradas com AES-256-GCM no estado local. O painel administrativo tem Basic Auth, allowlist CIDR e rate limit.

O CI valida sintaxe JavaScript, testes Go com race detector, go vet, compilação linux/arm/v5 e construção da imagem Docker. **CI aprovado não equivale a teste físico.**

## Limites físicos

O E50UG usa CPU EN7562CT e aceita imagens Container arm32v5. A MikroTik recomenda armazenamento externo para volumes Container e desaconselha NAND interna. O projeto mantém runtime/dados na NAND por requisito, então é obrigatório medir pacote, extração e margem livre. Se o espaço seguro não existir, parar.

## Estrutura

- `local-service/`: backend Go, adaptadores Mercado Pago/InfinitePay, painel administrativo e imagem ARMv5.
- `hotspot/`: portal de cadastro/login, painel do cliente, janela temporária de pagamento e checkout.
- `routeros/`: diagnóstico, Hotspot, rede Container, certificados, webhook, backup USB e implantação.
- `docs/DEPLOYMENT.md`: implantação controlada.
- `docs/ACCEPTANCE-TESTS.md`: testes de homologação.
- `docs/LOCAL-SERVICE-SECURITY.md`: segredos, REST, TLS e painel.
- `docs/USB-BACKUP-RESTORE.md`: backup e restauração.

## Antes de executar

1. Não resetar o MikroTik.
2. Criar backup binário criptografado e testar cópia no USB.
3. Executar somente `routeros/00-preflight.rsc`.
4. Conferir portas, bridge, DHCP, rotas, DNS, disco, device-mode e arquivos existentes.
5. Confirmar o tipo de WAN com o provedor (DHCP, PPPoE, IP estático, VLAN ou vínculo MAC).
6. Seguir `docs/DEPLOYMENT.md` e concluir todos os testes físicos antes de aceitar clientes.

Nunca comite tokens, senhas, CPF, dados de clientes ou exports sensíveis. Não compartilhe credenciais em chat.

## Links úteis

- [Guia de implantação](docs/DEPLOYMENT.md)
- [Estado de implementação](docs/IMPLEMENTATION-STATUS.md)
- [Matriz de requisitos](docs/REQUIREMENTS-MATRIX.md)
- [Testes de aceitação](docs/ACCEPTANCE-TESTS.md)
- [Backup USB](docs/USB-BACKUP-RESTORE.md)
- [MikroTik Container docs](https://manual.mikrotik.com/docs/containers/)
- [E50UG / hEX Refresh](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)
- [Documentação Checkout InfinitePay](https://www.infinitepay.io/checkout-documentacao)

O PR permanece draft até a homologação física. Nenhum dado de cliente ou pagamento fictício é usado pelo backend; os dados do painel vêm do cadastro local e das sessões reais do RouterOS.
