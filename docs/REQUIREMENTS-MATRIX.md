# Matriz de requisitos — Hotspot Pix E50UG

| Requisito | Meta | Estado do código | Validação ainda necessária |
|---|---|---|---|
| Hospedagem | Tudo no E50UG | Serviço Container ARMv5 preparado | Pacote, NAND e desempenho físico |
| Armazenamento | NAND interna; USB só backup | Layout e documentação preparados | Espaço real e desgaste |
| Portal | Português, login e checkout | Portal e JS implementados | HTTPS, arquivos e Hotspot real |
| Preço | R$ 15,00 | Backend fixa 1500 centavos | Cobrança teste Mercado Pago |
| Validade | 24 horas corridas | Ledger absoluto de créditos | NTP, reboot e concorrência |
| Velocidade | Sem limite do projeto | Perfil sem rate-limit | Inspecionar filas e limites globais |
| Aparelhos | 3 simultâneos | Perfil shared-users=3 | Testar 1/2/3/4 sessões |
| Trial | 10m, reset 1d | Script de perfil pronto | Preservar login-by e testar MAC |
| Cadastro | Telefone + senha | Backend/portal implementados | Teste ponta a ponta |
| Pix | Criar cobrança | Mercado Pago server-side | Credencial de teste |
| QR/copia e cola | Exibir cliente | UI implementada | Certificados e browser |
| Confirmação | Não confiar no browser | Consulta API Mercado Pago | Teste de estados reais |
| Provisionamento | Após aprovação | REST HTTPS implementado | Conta REST e TLS no E50UG |
| Renovação | Mesma conta, +24h | Ledger e senha verificada | Concorrência e reboot |
| Chargeback | Reverter crédito | Ledger e reconciliação periódica | Testar eventos reais; não instantâneo |
| Painel MP | Trocar token/conta | /admin com Basic Auth + CIDR | IP administrativo e HTTPS |
| Backup | USB | Script manual e layout definidos | Testar gravação e restauração |
| HTTPS | Portal e API confiáveis | IP Cloud + ACME DNS-01 preparados | Emitir, exportar e testar no E50UG |
| Produção | Seguro | Ainda não aprovado | Todos os testes físicos e de aceitação |

## Templates RouterOS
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

## Documentos

- docs/PRE-INSTALL-READINESS.md
- docs/INTERNAL-NAND-DEPLOYMENT.md
- docs/LOCAL-SERVICE-SECURITY.md
- docs/ACCEPTANCE-TESTS.md
- routeros/06-usb-backup-template.rsc

## Critério de liberação

Todos os testes físicos e de aceitação devem passar. A instalação na NAND é uma exceção à recomendação MikroTik e só pode avançar se houver margem de armazenamento suficiente. Não aceitar pagamentos reais antes da homologação.
