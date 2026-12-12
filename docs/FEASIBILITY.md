# ErnestoNet — viabilidade técnica e limites atuais

## Plataforma

- MikroTik E50UG / hEX Refresh, RouterOS 7.20.8 Long-term conforme diagnóstico.
- CPU EN7562CT; Container linux/arm/v5.
- Portal, backend Go, estado e certificados dentro do MikroTik; sem VPS ou banco de aplicação externo.
- NAND interna para runtime e dados por requisito do projeto; USB somente backup. A MikroTik recomenda armazenamento externo para Container e desaconselha NAND interna. Medir espaço real após instalar pacote e extrair imagem; interromper se a margem for insegura.

## Produto

- Plano padrão R$ 15,00 por 24 horas corridas.
- Cadastro por nome, telefone, e-mail e senha; cadastro não libera acesso.
- Até três MACs persistentes por conta e até três sessões simultâneas.
- Sem limite de banda/franquia imposto pelo projeto.
- Janela temporária de 10 minutos por MAC para acessar o portal e concluir pagamento. Não é degustação nem plano gratuito.
- Painel do cliente com vencimento, tempo restante e dispositivos.
- Painel administrativo com nome/telefone/e-mail, conexões atuais, MAC/IP/hostname real, pagamento, gateway, bloqueio e liberação.

## Provedores implementados

### Mercado Pago
- Criação de Pix, QR/copia e cola e recuperação de cobrança.
- Consulta server-side e validação de ID, referência externa, valor e moeda.
- O browser não pode informar status de aprovação.
- Reconciliação periódica de reembolsos/chargebacks.

### InfinitePay Checkout Integrado
- Criação de link de pagamento, order_nsu, validade e pagamento único; exige Checkout Integrado habilitado na conta InfinitePay.
- Retorno do checkout ao portal e webhook HTTPS isolado na porta 8444.
- Webhook não possui assinatura; o backend confirma cada pagamento em /payment_check e valida success, paid e amount original.
- Checkout não oferece sandbox. O primeiro teste exige compra real de baixo valor.
- Cartão permanece habilitado mesmo quando Pix é habilitado; só o Pix pode ser ligado/desligado.
- CGNAT impede webhook de entrada; nesse cenário o comprador precisa retornar ao portal para a confirmação server-side.
- Avisos de estorno/cancelamento são sinalizados para revisão; a API não oferece consulta documentada de estorno que permita revogar automaticamente com segurança.
- Outros gateways exigem adaptadores próprios.

## Identificação de dispositivos

O backend consulta /ip/hotspot/active e cruza IP com DHCP leases para obter MAC e hostname. Relaciona a sessão com a conta autenticada. Nome customizado do cliente prevalece; se não houver hostname nem nome customizado, o painel mostra “Não identificado pelo roteador”. Não tenta adivinhar modelo ou fabricante.

## Bloqueios para produção

- Instalar Container no E50UG e confirmar device-mode.
- Confirmar espaço NAND, VETH, WAN/LAN, DHCP/PPPoE/VLAN e firewall.
- Emitir e testar certificados HTTPS.
- Confirmar acesso REST e IP real de cliente visto pelo Container.
- Testar porta pública 8444 ou validar o caminho alternativo de retorno se CGNAT.
- Configurar credenciais reais do provedor e executar testes autorizados.
- Homologar cadastro, 3 MACs, 3 sessões, janela 10m, pagamento, renovação, expiração, bloqueio, reboot, energia, backup e restauração.

**A integração contínua e a construção ARMv5 não comprovam operação física. O sistema não está aprovado para produção até todos os testes de aceitação passarem.**
