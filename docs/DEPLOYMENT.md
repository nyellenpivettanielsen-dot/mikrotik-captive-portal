# Implantação controlada no E50UG — RouterOS 7.20.8

## Estado

O código contém portal Hotspot com cadastro e painel do cliente, serviço Go ARMv5, painel administrativo com identidade real de clientes/dispositivos/sessões/pagamentos, Mercado Pago Pix, InfinitePay Checkout, confirmação server-side, provisionamento e ledger de 24h. **Nada foi instalado nem homologado no E50UG físico.** Não aceitar pagamentos reais.

## Arquitetura

```text
Internet Ethernet do provedor
          |
          v
MikroTik E50UG — WAN, LAN, DHCP/DNS, firewall, Hotspot e Container Pix
          |
          v
Roteador Wi-Fi em AP/Bridge — sem DHCP/NAT próprios
          |
          v
Clientes
```

Portal, backend, estado, credenciais cifradas e certificados ficam no MikroTik. USB é somente backup. Mercado Pago/InfinitePay, IP Cloud/Let's Encrypt, DNS e NTP são serviços externos inevitáveis; não existe VPS ou banco de aplicação externo.

## Etapa 0 — preservar e diagnosticar

1. Não resetar o MikroTik.
2. Fazer backup binário criptografado e confirmar USB.
3. Executar somente routeros/00-preflight.rsc.
4. Inspecionar ether ports, bridge ports, interface lists, DHCP client/server, pools, rotas, DNS, serviços, firewall, arquivos e discos.
5. Confirmar com o provedor DHCP, PPPoE, IP estático, VLAN ou vínculo de MAC.
6. Redigir números de série, MACs e IPs públicos antes de compartilhar o diagnóstico.

## Etapa 1 — preparar NAND e device-mode

1. Confirmar se o armazenamento persistente usa prefixo flash/.
2. Medir NAND livre antes de instalar. O diagnóstico anterior encontrou aproximadamente 104,4 MB livres.
3. A MikroTik recomenda armazenamento externo para Container e desaconselha NAND interna. A opção NAND é exceção ao recomendado e só avança se houver margem segura.
4. Instalar primeiro o pacote extra container-7.20.8-arm.npk, da mesma versão RouterOS e plataforma arm.
5. Habilitar hotspot=yes, container=yes e scheduler=yes com routeros/07; seguir o prompt de confirmação física (toque breve no RESET, sem segurar para reset de fábrica).

## Etapa 2 — diretórios e portal

1. Executar routeros/16-create-local-directories-template.rsc. Detecta flash/ e copia a pasta Hotspot atual sem sobrescrevê-la.
2. Enviar para appRoot/portal os arquivos do diretório hotspot do GitHub, incluindo `login.html`, `account-portal.js`, `status.html`, `trial.html`, `pix-config.js`, `pix-checkout.js`, `device-registry.js`, `css/` e demais recursos locais. Copiar também o `alogin.html` da raiz do repositório para appRoot/portal/alogin.html. Preserve páginas padrão não incluídas no repositório.
3. Executar routeros/17-hotspot-html-directory-template.rsc para apontar o perfil Hotspot à cópia.
4. Criar o perfil plano-24h com shared-users=3; session-timeout=0s, sem rate-limit. A validade absoluta vem do backend. O backend mantém no máximo três MACs registrados por conta; o quarto login é desconectado até que o cliente remova um aparelho antigo no painel da conta.
5. Não habilitar `trial` manualmente nesta etapa. Depois de criar o servidor Hotspot na etapa 6, executar `routeros/21-trial-10min-template.rsc`; ele ativa a janela de pagamento de 10 minutos por MAC e reset de 3650 dias. Não é degustação nem crédito de 24h.

## Etapa 3 — relógio e certificado público

1. Configurar WAN/DNS.
2. Executar routeros/11-time-sync-template.rsc e confirmar NTP sincronizado.
3. Executar routeros/12-public-acme-certificate-template.rsc para IP Cloud DDNS e Let's Encrypt ACME DNS-01. Não exige domínio comprado nem porta 80 aberta para sn.mynetname.net.
4. Aguardar certificado válido.
5. Executar routeros/13-hotspot-https-profile-template.rsc. Associa hostname/certificado e acrescenta login-by=https preservando métodos existentes. Mantém https-redirect=no para evitar interceptação TLS de sites externos; o Hotspot anuncia captive portal por DHCP quando certificado e hostname estão válidos.

## Etapa 4 — rede privada e REST

1. Conferir LAN, WAN e endereços antes do template 08. Ele cria VETH/bridge privada 172.31.255.0/29, NAT, encaminhamento da API local 8443 e encaminhamento WAN isolado da porta 8444 para o webhook InfinitePay.
2. Executar routeros/09-rest-certificate-template.rsc. Cria CA/certificado interno para Container → RouterOS REST e exporta somente a CA pública para appRoot/certs/router-ca.crt.
3. Executar routeros/10-rest-user-template.rsc. Usuário dedicado e serviço www-ssl limitado ao VETH; API, API-SSL, FTP, Telnet e WWW desativados.
4. Executar routeros/14-export-api-cert-template.rsc. Exporta api.crt/api.key para appRoot/certs e reinicia Container somente quando fingerprint mudar.
5. Salvar esse script no RouterOS como appRoot/refresh-api-cert.rsc e executar routeros/15-schedule-cert-refresh-template.rsc. Requer scheduler=yes.

## Etapa 5 — Container local

1. Baixar o artefato `hotspot-pix-armv5-experimental` no [GitHub Actions run #48978477250](https://github.com/nyellenpivettanielsen-dot/mikrotik-captive-portal/actions/runs/48978477250), extrair `hotspot-pix-armv5.tar` e enviá-lo para appRoot/hotspot-pix-armv5.tar. O artefato deste build expira em 11/01/2027; pode ser reconstruído pelo CI a partir da branch feature/ernestonet-device-registry.
2. Executar routeros/18-create-local-container-template.rsc depois de preencher localmente os placeholders.
3. O template usa sintaxe RouterOS 7.20.8: /container/mounts add name=..., propriedade mounts= e envlists=. Não usar mountlists= de versões posteriores.
4. O serviço usa mounts NAND appRoot/data → /var/lib/hotspot e appRoot/certs → /certs. Tokens e API Keys não ficam no envlist; configurar o provedor ativo pelo painel /admin depois do primeiro start.
5. A senha REST, DATA_ENCRYPTION_KEY, ADMIN_PASSWORD e ADMIN_ALLOWED_CIDRS são segredos locais; nunca enviar ao GitHub ou chat.
6. Aguardar importação terminar com status=stopped e executar routeros/19-start-local-container-template.rsc.
7. Confirmar status=running e https://<dns-name-ip-cloud>:8443/healthz.

## Etapa 6 — configuração e teste

1. Configurar PORTAL_ORIGIN como https:// seguido do dns-name do IP Cloud.
2. Acessar /admin a partir do IP administrativo permitido e configurar Mercado Pago (Access Token) ou InfinitePay (ativar Checkout Integrado na conta e informar InfiniteTag e API Key). O provedor salvo por último fica ativo.
3. Criar o servidor Hotspot com routeros/20-hotspot-server-template.rsc somente depois de confirmar IP e DHCP na LAN.
4. Executar `routeros/03-walled-garden-mercadopago.rsc`; ele libera apenas o checkout hospedado InfinitePay após o fim da janela temporária, sem liberar navegação geral.
5. Executar `routeros/21-trial-10min-template.rsc` para ativar a janela temporária de pagamento de 10 minutos por MAC (aproximadamente uma vez por aparelho).
6. Conectar notebook por cabo à LAN e testar certificado, CORS, API, REST, cadastro com nome, painel do cliente, identificação de MAC/IP/hostname, login pago, janela de pagamento, Mercado Pago em sandbox e, se escolhido, InfinitePay com transação real de baixo valor (não existe sandbox).
7. Aprovar todos os testes de aceitação.
8. Somente depois conectar roteador Wi-Fi em AP/Bridge.

Procedimento de restauração: `docs/USB-BACKUP-RESTORE.md`.

## Webhook InfinitePay e CGNAT

O Container escuta o webhook em HTTPS TCP/8444 com um handler isolado que não expõe /admin nem as APIs de cliente. O template 08 encaminha somente essa porta da WAN. A URL padrão é `https://<dns-name-ip-cloud>:8444/api/v1/webhooks/infinitepay`; pode ser substituída por `INFINITEPAY_WEBHOOK_URL`. Confirme de uma rede externa que a porta está alcançável. Se a operadora usar CGNAT, a notificação de entrada não chegará; o comprador precisa retornar ao portal depois de pagar para que o backend consulte `/payment_check`. O aviso de estorno InfinitePay é unsigned e fica para revisão administrativa, não deve ser tratado como prova isolada.

## Backup USB

routeros/06-usb-backup-template.rsc copia backup RouterOS criptografado, rootfs, data, certs, portal e scripts. Ajustar o nome real do disco e o prefixo NAND. Guardar DATA_ENCRYPTION_KEY e senhas de recuperação com segurança; sem a chave, os dados cifrados não podem ser recuperados. O USB deve ficar fisicamente protegido.

## Bloqueios que exigem hardware

- tipo real de WAN e portas WAN/LAN;
- pacote Container compatível e espaço após extração;
- confirmação física device-mode;
- certificado IP Cloud emitido e exportado;
- IP administrativo separado dos clientes;
- restauração do backup USB;
- testes reais de queda de energia, reboot, NTP, Mercado Pago, InfinitePay, webhook público/CGNAT e chargeback.

A NAND interna contraria a recomendação do fabricante e pode sofrer desgaste; o RouterOS pode atrasar gravações por até cerca de 40 segundos. Alimentação estável/UPS é recomendada. Se a margem de armazenamento for insegura, parar.

**O PR continua draft. Não mesclar como produção nem aceitar pagamentos reais antes de homologar no aparelho físico.**
