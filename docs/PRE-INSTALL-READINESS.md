# Preparação antes da instalação — E50UG Hotspot Pix

## Objetivo

Preparar o E50UG para receber a internet do provedor, controlar o Hotspot, executar o serviço Pix local e distribuir a rede pelo roteador Wi-Fi em modo AP/Bridge. Portal, backend e dados ficam no MikroTik; USB é somente backup. O Mercado Pago é o provedor financeiro externo acessado por HTTPS.

**Estado: protótipo de código; não instalado nem homologado no aparelho físico. Não aceitar pagamentos reais.**

## Topologia desejada

```text
Internet Ethernet do provedor
          |
          v
MikroTik E50UG (WAN, DHCP/DNS, firewall, Hotspot, Pix Container)
          |
          v
Roteador Wi-Fi em Access Point / Bridge
          |
          v
Celulares e notebooks dos clientes
```

O cabo do provedor pode entrar na ether1 (PoE IN), mas não presumir WAN/LAN. Confirmar DHCP, PPPoE, IP estático, VLAN ou vínculo de MAC com o provedor. O Wi-Fi deve ter DHCP/NAT próprios desligados.

## Diagnóstico conhecido

- E50UG / hEX Refresh.
- RouterOS 7.20.8 Long-term.
- 512 MB RAM; 128 MB NAND; cerca de 104,4 MB livres no preflight anterior.
- CPU EN7562CT; imagem Container linux/arm/v5.
- Container ainda não instalado.
- device-mode anterior era home: Hotspot, Container e Scheduler precisam ser habilitados explicitamente.
- NTP client estava desabilitado.
- Não havia servidor Hotspot configurado.
- Arquivos Hotspot preexistentes devem ser preservados antes de substituição.
- API, API-SSL, FTP, Telnet, WWW e outros serviços estavam habilitados; precisam de endurecimento sem perder WinBox.

## O que já foi desenvolvido no GitHub

- Portal em português com cadastro independente, login da conta, painel do cliente, checkout PIX e página de status após conexão.
- Serviço Go ARMv5 local, QR/copia e cola, consulta server-side, provisionamento REST e vencimento absoluto.
- Ledger de créditos de 24h e reconciliação periódica de reembolso/chargeback.
- Painel /admin com clientes, conexões, cobranças, bloqueio/liberação e configuração do Access Token, protegido por HTTPS, usuário/senha e allowlist de IP.
- Degustação RouterOS de 10 minutos por MAC, com reset em 3650 dias.
- Rotação de token consciente da conta: pedidos da mesma conta são atualizados; pedidos de outra conta mantêm token anterior cifrado.
- Preflight somente leitura ampliado.
- Templates RouterOS para perfil pago, trial de 10 minutos (script 21), device-mode, VETH/NAT, REST, NTP, IP Cloud ACME, HTTPS e refresh do certificado.
- Modelo de backup criptografado para USB.

## O que ainda depende do aparelho

1. Inspecionar ether ports, bridge ports, interface lists, DHCP client, rotas, DNS, firewall, serviços, discos e arquivos.
2. Confirmar nome e membros da lista WAN, IP LAN e prefixo NAND persistente (se existir pasta flash, arquivos de execução devem ficar dentro dela).
3. Confirmar pacote Container exato para RouterOS 7.20.8 e medir espaço após extração.
4. Instalar primeiro container-7.20.8-arm.npk; depois habilitar hotspot=yes, container=yes e scheduler=yes em device-mode, seguindo a confirmação física indicada no terminal.
5. Emitir certificado público IP Cloud/ACME e testar exportação para o Container.
6. Configurar VETH e NAT sem conflito, REST TLS, usuário REST e allowlist administrativa.
7. Testar backup e restauração no USB real.

## Limite de armazenamento

A MikroTik recomenda armazenamento externo para volumes Container e desaconselha NAND interna. O requisito deste projeto é manter runtime e dados na NAND e USB somente para backup; isso é uma exceção e traz risco de desgaste. O preflight anterior encontrou cerca de 104,4 MB livres, mas a instalação só pode avançar após medir pacote, extração e margem para atualizações. RouterOS pode manter escrita em cache por até cerca de 40 segundos; perda abrupta de energia pode corromper arquivos. Alimentação estável/UPS é recomendada.

Se não houver espaço seguro, parar. Não mover os dados para USB sem nova autorização.

## HTTPS local

O RouterOS pode emitir certificado público Let's Encrypt para o hostname IP Cloud via DNS-01. O mesmo hostname é usado pelo Hotspot e pela API local na porta 8443. Com hostname e certificado válido, RouterOS anuncia captive portal por DHCP. O perfil usa https-redirect=no para evitar interceptação de HTTPS externo; a URL da API é injetada pelo login.html usando o hostname Hotspot. A CA interna separada protege a conexão Container → RouterOS REST.

## Segurança

- Access Token Mercado Pago somente no backend; nunca no JavaScript ou GitHub.
- REST RouterOS com usuário dedicado, HTTPS, certificado validado e origem /32.
- O grupo REST precisa de write amplo; firewall e address /32 reduzem exposição, mas não criam privilégio por menu.
- WinBox/SSH devem ser limitados à rede administrativa depois de identificar a porta/IP de gestão.
- Não expor WinBox, SSH, API, REST ou painel admin à rede pública Hotspot.
- Usar credenciais de teste Mercado Pago até completar homologação.
- Backup deve incluir backup RouterOS criptografado, state.json, certificados/chaves e cópia segura da DATA_ENCRYPTION_KEY.

## Teste por cabo antes do Wi-Fi

1. Notebook recebe IP/gateway/DNS do MikroTik.
2. Portal abre por HTTPS e login CHAP funciona.
3. Criar servidor Hotspot com routeros/20-hotspot-server-template.rsc depois de confirmar IP e DHCP ativos na LAN.
4. Trial de 10 minutos funciona e reseta em 1 dia.
4. A mesma conta aceita três sessões e recusa a quarta.
5. Pix teste gera QR/copia e cola e só libera após confirmação server-side.
6. Renovação antecipa/estende o vencimento corretamente.
7. Reembolso/chargeback remove o crédito correspondente.
8. Reboot, NTP, falha de internet, backup e restauração funcionam.

O roteador Wi-Fi entra somente depois desses testes por cabo.

## Limite entre código e instalação

O GitHub pode desenvolver e testar código, mas não pode confirmar o espaço físico da NAND, a porta WAN real, o botão de confirmação de device-mode, o certificado emitido, o IP visto pelo Container ou a gravação/restauração no USB. Esses itens precisam de teste no equipamento.

**Não instalar em produção nem aceitar pagamentos reais antes de todos os testes físicos e de aceitação.**
