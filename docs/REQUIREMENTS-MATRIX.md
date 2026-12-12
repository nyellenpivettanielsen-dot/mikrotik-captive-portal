# Matriz de requisitos — Hotspot Pix E50UG

| Requisito | Meta | Estado do código | Validação ainda necessária |
|---|---|---|---|
| Hospedagem | Tudo no E50UG | Serviço local Container ARMv5 | Pacote, NAND e desempenho físico |
| Armazenamento | NAND; USB só backup | root-dir + mounts locais e backup USB | Espaço real, desgaste e restauração |
| WAN/LAN | Provedor → MikroTik → AP | Templates de rede preparados | Tipo de autenticação e portas reais |
| Portal | Português, CHAP/HTTPS | Implementado | Certificado e Hotspot real |
| Preço | R$ 15,00 | Backend fixa 1500 centavos | Cobrança teste Mercado Pago |
| Validade | 24h corridas | Ledger usa date_approved | NTP, reboot e concorrência |
| Velocidade | Sem limite do projeto | Perfil sem rate-limit | Verificar filas/limites globais |
| Aparelhos | 3 dispositivos registrados por conta e até 3 sessões simultâneas | Registry persistente de MAC, verificação por sessão ativa RouterOS, remoção/renomeação; shared-users=3 | Testar 1/2/3/4 MACs, DHCP hostname, MAC aleatório e remoção |
| Degustação grátis | 10 minutos por MAC | Link `$(trial)` no portal e perfil `ernestonet-trial-10m`; reset em 3650 dias | Validar trial, limite e retorno ao portal em hardware |
| Cadastro | Telefone, e-mail e senha, independente da compra | Endpoint local de cadastro; conta sem plano fica bloqueada no Hotspot | Teste ponta a ponta |\n| Painel do cliente | Conta, aparelhos, validade, tempo restante | API autenticada e tela pós-login | Testar no Android/iOS e Hotspot real |
| Renovação | Mesma conta, +24h | Senha verificada e ledger | Teste antecipado/expirado |
| Pix | Criar cobrança | Mercado Pago server-side | Credencial de teste |
| QR/copia e cola | Exibir ao cliente | Implementado | Certificado e browser real; checkout desabilitado até token válido |
| Recuperar Pix | Após refresh/fechar página | Endpoint telefone/senha + rate limit | Teste no celular |
| Confirmação | Não confiar no browser | Consulta API com referência/valor/moeda | Estados reais Mercado Pago |
| Provisionamento | Só após aprovação | RouterOS REST HTTPS | Certificado e usuário REST |
| Reembolso/chargeback | Reverter crédito | Reconciliação periódica | Testar casos reais; não é instantâneo |
| Painel administrativo | Clientes, sessões, pagamentos, bloquear/liberar | /admin com HTTPS, Basic Auth, CIDR e APIs RouterOS | Validar permissões e ações reais no roteador |\n| Painel MP | Configurar/trocar token | Aba PIX em /admin com validação e cifragem | IP administrativo e HTTPS |
| HTTPS | Portal/API confiáveis | IP Cloud + ACME DNS-01 | Emitir e testar no E50UG |
| Backup | USB | Script manual + restore documentado | Testar USB e restauração |
| Produção | Seguro | Não aprovado | Homologação física completa |

## Templates RouterOS

- routeros/00-preflight.rsc
- routeros/01-hotspot-profile.rsc
- routeros/03-walled-garden-mercadopago.rsc (no-op seguro; API é server-side)
- routeros/04-admin-security-template.rsc
- routeros/06-usb-backup-template.rsc
- routeros/07-enable-required-device-mode.rsc
- routeros/08-container-network-template.rsc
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

## Documentos

- docs/PRE-INSTALL-READINESS.md
- docs/DEPLOYMENT.md
- docs/INTERNAL-NAND-DEPLOYMENT.md
- docs/LOCAL-CONTAINER-FEASIBILITY.md
- docs/LOCAL-SERVICE-SECURITY.md
- docs/ADMIN-PANEL-PLAN.md
- docs/USB-BACKUP-RESTORE.md
- docs/ACCEPTANCE-TESTS.md

## Critério de liberação

Todos os testes físicos e de aceitação devem passar. A instalação na NAND é uma exceção à recomendação MikroTik e só pode avançar se houver margem de armazenamento suficiente. Não aceitar pagamentos reais antes da homologação.
