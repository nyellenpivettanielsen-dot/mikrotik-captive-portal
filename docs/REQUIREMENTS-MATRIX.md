# Matriz de requisitos — ErnestoNet / E50UG

| Requisito | Meta | Estado do código | Validação ainda necessária |
|---|---|---|---|
| Hospedagem | Tudo no E50UG | Container local ARMv5 | Pacote, NAND, desempenho e reboot físico |
| Armazenamento | NAND; USB só backup | root-dir + mounts locais e backup USB | Espaço real, desgaste e restauração |
| WAN/LAN | Provedor → MikroTik → AP | Templates de rede e VETH | Topologia, PPPoE/VLAN, firewall e NAT |
| Portal | Português, CHAP/HTTPS | Implementado | Certificado e Hotspot real |
| Cadastro | Nome, telefone, e-mail e senha | API local e painel do cliente | Testar cadastro e recuperação |
| Preço | R$ 15,00 | Backend fixa 1500 centavos por padrão | Confirmar preço comercial |
| Validade | 24h corridas | Ledger soma créditos a partir da aprovação | NTP, reboot e concorrência |
| Velocidade | Sem limite do projeto | Perfil sem rate-limit | Verificar filas/limites globais |
| Aparelhos | 3 MACs por conta e até 3 sessões | MAC observado pelo RouterOS; hostname DHCP; nome salvo pelo cliente | Testar 1/2/3/4 MACs, MAC privado, hostname e remoção |
| Janela de pagamento | 10 min por MAC para concluir compra | RouterOS trial 10m, rotulado como acesso temporário para pagamento | Validar limite e retorno ao portal em hardware |
| Mercado Pago | Pix | Criação, QR, consulta server-side e validação de referência/valor/moeda | Credenciais sandbox e produção |
| InfinitePay | Checkout Pix/link | Link de pagamento, retorno e webhook isolado; /payment_check valida server-side | Sem sandbox; compra real baixa, webhook público e CGNAT |
| Outros gateways | Arquitetura extensível | Adaptador específico necessário por gateway | Implementar e testar cada provedor |
| Confirmação | Nunca confiar no browser/webhook sozinho | Mercado Pago consultado por API; InfinitePay validada em payment_check | Testes de pagamento real e respostas adversas |
| Provisionamento | Só após pagamento confirmado | RouterOS REST HTTPS | Certificado e usuário REST no E50UG |
| Reembolso | Não manter acesso indevido | Mercado Pago reconcilia; InfinitePay sinaliza aviso para revisão manual | Testar estorno em cada gateway |
| Painel cliente | Conta, validade, dispositivos | Implementado | Testar Android/iOS/Windows |
| Painel administrativo | Cliente, sessão, dispositivo, pagamento, bloqueio/liberação | Nome, telefone, e-mail, MAC/IP/hostname, gateway e estado | Validar ações reais no roteador |
| Segurança | Segredos protegidos | AES-GCM, HTTPS, Basic Auth, allowlist, rate limit | Revisão física de firewall e segredos |
| Produção | Seguro e repetível | Não aprovado | Homologação física completa |

## Templates RouterOS

- routeros/00-preflight.rsc
- routeros/01-hotspot-profile.rsc
- routeros/03-walled-garden-mercadopago.rsc (checkout hospedado InfinitePay somente)
- routeros/04-admin-security-template.rsc
- routeros/06-usb-backup-template.rsc
- routeros/07-enable-required-device-mode.rsc
- routeros/08-container-network-template.rsc (inclui encaminhamento isolado do webhook 8444)
- routeros/09-rest-certificate-template.rsc
- routeros/10-rest-user-template.rsc
- routeros/11-time-sync-template.rsc
- routeros/12-public-acme-certificate-template.rsc
- routeros/13-hotspot-https-profile-template.rsc
- routeros/14-export-api-cert-template.rsc
- routeros/15-schedule-cert-refresh-template.rsc
- routeros/16-create-local-directories-template.rsc
- routeros/17-hotspot-html-directory-template.rsc
- routeros/18-create-local-container-template.rsc
- routeros/19-start-local-container-template.rsc
- routeros/20-hotspot-server-template.rsc
- routeros/21-trial-10min-template.rsc

## Critério de liberação

Todos os testes físicos e de aceitação devem passar. A instalação na NAND é exceção à recomendação do fabricante e só pode avançar se houver margem de armazenamento suficiente. Não aceitar pagamentos reais antes da homologação.
