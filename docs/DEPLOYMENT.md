# Implantação controlada no E50UG

## Estado

O repositório contém portal, serviço Go ARMv5, painel administrativo, consulta Pix server-side, provisionamento Hotspot, ledger de créditos de 24h e reconciliação de reembolsos/chargebacks. Nada foi instalado nem homologado no E50UG físico. O checkout continua desativado até TLS e rede estarem configurados.

## Arquitetura definida

```text
Internet Ethernet do provedor
          |
          v
MikroTik E50UG (WAN, LAN, DHCP, Hotspot, firewall)
          |
          v
Roteador Wi-Fi em Access Point / Bridge
          |
          v
Celulares e notebooks
```

Portal, backend, estado JSON, tokens cifrados e certificados ficam no próprio MikroTik. USB é somente para backup. O serviço usa Container ARMv5 porque RouterOS nativo não oferece um endpoint HTTP público seguro e customizável para o portal chamar sem expor credenciais do Mercado Pago.

## Etapa 0 — preservar

1. Não resetar o MikroTik.
2. Fazer backup binário criptografado e verificar cópia no USB.
3. Executar somente routeros/00-preflight.rsc.
4. Inspecionar portas, bridge ports, interface lists, DHCP client, rotas, DNS, serviços, firewall, arquivos e discos.
5. Confirmar com o provedor DHCP, PPPoE, IP estático, VLAN ou vínculo MAC.
6. Inspecionar os arquivos Hotspot existentes antes de substituir qualquer coisa.

## Etapa 1 — rede

Não presumir WAN/LAN antes de revisar o preflight. O cabo do provedor pode entrar na ether1, que é PoE IN, mas o método de autenticação precisa ser confirmado. Definir bridge, DHCP, DNS, NAT e firewall de acordo com a configuração real. O roteador Wi-Fi será AP/Bridge com DHCP/NAT próprios desligados.

Antes de copiar o portal, executar routeros/16-create-local-directories-template.rsc para preparar rootfs/data/certs/portal e preservar os arquivos originais. Depois do upload, usar routeros/17-hotspot-html-directory-template.rsc para apontar o perfil ao portal novo.\n\n## Etapa 2 — Hotspot local

- Confirmar interface LAN, pool DHCP, DNS e servidor Hotspot.
- Criar/atualizar o perfil plano-24h com shared-users=3.
- O session-timeout=1d não substitui a validade comercial absoluta.
- Configurar Trial de 10m/reset 1d preservando métodos de login existentes.
- Copiar portal somente após backup dos arquivos originais.
- Testar login, Trial e 1/2/3/4 sessões usando notebook por cabo.

## Etapa 3 — Container na NAND interna

O requisito é manter root-dir, estado e certificados na NAND; USB somente backup. A MikroTik recomenda armazenamento externo para volumes Container e desaconselha NAND interna. Esta é uma exceção assumida, não uma recomendação do fabricante.

O E50UG/EN7562CT só aceita imagens arm32v5. O diagnóstico anterior encontrou cerca de 104,4 MB livres, mas precisamos medir o pacote Container e a extração real. Se a margem restante for insegura, parar.

1. Confirmar prefixo NAND persistente em /file print detail (se existir pasta flash, usar dentro dela).
2. Instalar pacote Container exatamente compatível com RouterOS instalado.
3. O preflight anterior mostrou device-mode=home, que desabilita Hotspot e Container. Habilitar somente hotspot=yes, container=yes e scheduler=yes com uma única alteração, depois confirmar fisicamente em até 5 minutos por ciclo de energia (desligar/ligar; reboot normal cancela). Use routeros/07-enable-required-device-mode.rsc somente depois do backup.
4. Importar TAR ARMv5 construído no computador via /container/add file=....
5. Definir root-dir e mounts dentro da NAND confirmada.
6. Criar VETH/bridge privada, NAT de saída e regras de acesso mínimas.
7. Configurar variáveis do local-service/config.example.env sem colocar valores reais no GitHub.
8. Iniciar Container e medir novamente NAND e RAM.

Depois do device-mode, usar os templates 08, 09 e 10 somente após conferir IPs e certificado. O template 08 ainda exige validar a rede WAN/LAN real. O 09 cria uma CA interna apenas para o REST; o certificado público do portal/API é outro requisito.

## Etapa 4 — segurança, TLS e Mercado Pago

- O RouterOS pode obter certificado público Let's Encrypt para o hostname IP Cloud via DNS-01; não exige domínio comprado nem porta 80 aberta para sn.mynetname.net.
- O mesmo hostname é usado no Hotspot e na API local na porta 8443. O login.html injeta o hostname RouterOS dinamicamente. Com certificado válido, o Hotspot anuncia captive portal por DHCP; manter https-redirect=no para não interceptar TLS de sites externos.
- Executar scripts 12 e 13; exportar cert/key para o Container com script 14 e agendar atualização com script 15.
- O certificado do REST interno continua sendo a CA separada criada pelo script 09.
- O serviço usa REST RouterOS por HTTPS, usuário dedicado e origem /32.
- O painel /admin exige Basic Auth, allowlist CIDR e HTTPS.
- ADMIN_ALLOWED_CIDRS deve ser IP de administração, nunca rede Hotspot.
- Access Token é validado e cifrado no state.json. Cada pedido guarda sua credencial cifrada.
- Usar credenciais de teste do Mercado Pago.

Antes de homologar validade e vencimento, executar routeros/11-time-sync-template.rsc depois de WAN/DNS estarem ativos e confirmar sincronização NTP.

## Etapa 5 — homologação

Seguir docs/ACCEPTANCE-TESTS.md:
- login CHAP e Trial;
- 3 sessões e rejeição da quarta;
- Pix pendente/aprovado/rejeitado/expirado;
- provisionamento somente após confirmação server-side;
- renovação antecipada e após vencimento;
- chargeback/reembolso de um e de múltiplos créditos;
- reinício, NTP, falha de internet e recuperação;
- painel administrativo fora/dentro da allowlist;
- backup e restauração pelo USB.

## Backup

Use routeros/06-usb-backup-template.rsc manualmente depois de confirmar o nome do disco e o caminho NAND. Inclua backup RouterOS criptografado, state.json, certificados/chaves e a chave DATA_ENCRYPTION_KEY guardada separadamente. O backup binário é específico do equipamento.

## Limitações reais

- Não foi executado no hardware físico.
- NAND interna para Container contraria recomendação do fabricante.
- Certificado público confiável e domínio ainda não foram definidos.
- IPs finais de WAN/LAN/VETH e allowlist de administração dependem do preflight da rede.
- Backup e restauração ainda precisam de teste com o USB real.
- Reembolso/chargeback é consultado periodicamente, não instantaneamente.

Não aceitar pagamentos reais nem declarar produção pronta antes de todos os testes físicos.
