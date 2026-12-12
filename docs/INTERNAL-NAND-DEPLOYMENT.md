# Implantação integral no E50UG — armazenamento interno

## Decisão de arquitetura

Portal, serviço Go, base de clientes, credenciais cifradas, certificados e Container ficarão no próprio E50UG. USB será usado exclusivamente para backup. Não haverá VPS, backend de aplicação ou banco externo. Mercado Pago e InfinitePay são provedores financeiros externos, acessados por HTTPS; não há VPS nem banco de aplicação externo.

## Aviso físico obrigatório

O E50UG (EN7562CT) suporta somente imagens Container arm32v5. A MikroTik recomenda fortemente disco externo para volumes Container e diz para evitar o armazenamento interno. Esta implantação na NAND é uma exceção ao recomendado pelo fabricante, assumida pelo requisito do projeto.

O diagnóstico anterior encontrou NAND de 128 MB e aproximadamente 104,4 MB livres. O pacote Container, extração real, certificados, estado e margem para atualizações precisam ser medidos no aparelho. **Se não houver margem livre segura, parar.** Não há garantia de vida útil da NAND ou ausência de desgaste.

Fontes oficiais:
- https://manual.mikrotik.com/docs/containers/
- https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh
- https://help.mikrotik.com/docs/spaces/ROS/pages/2555969/Certificates

## Onde cada coisa ficará

| Item | Local |
|---|---|
| RouterOS, Hotspot e firewall | NAND interna |
| Portal Hotspot | NAND interna |
| Container root-dir e binário Go | NAND interna |
| state.json, contas, ledger e tokens cifrados | NAND interna |
| Certificados e chaves TLS | NAND interna |
| Backup binário, estado e certificados | USB, somente backup |

## Layout

Confirmar primeiro se o armazenamento persistente aparece como flash/. Em alguns dispositivos, arquivos fora de flash/ ficam em RAM disk e desaparecem após reboot.

```text
hotspot-pix/
  rootfs/       # root-dir do Container
  data/         # state.json, montado em /var/lib/hotspot
  certs/        # api.crt, api.key e router-ca.crt, montado em /certs
  refresh-api-cert.rsc
```

Se o prefixo persistente for flash/, todos os caminhos devem ser ajustados para flash/hotspot-pix/.

## TLS público sem domínio comprado

O RouterOS pode usar IP Cloud DDNS e ACME DNS-01 para emitir certificado Let's Encrypt para o hostname *.sn.mynetname.net. O desafio DNS-01 não depende de abrir a porta 80. O Hotspot profile associa esse hostname ao servidor e cria uma entrada DNS local. O DHCP informa o captive portal aos clientes quando hostname e certificado válido estão configurados. O perfil usa https-redirect=no para evitar erros ao interceptar HTTPS externo; o login.html injeta $(hostname) para montar a API HTTPS local na porta 8443.

- Script 12: ativa IP Cloud e solicita certificado público.
- Script 13: associa hostname/certificado ao perfil Hotspot e acrescenta HTTPS aos métodos de login.
- Script 14: exporta o certificado/chave para o Container e reinicia o serviço somente quando o fingerprint muda.
- Script 15: agenda a verificação diária de renovação. Por isso device-mode precisa permitir scheduler=yes.
- O certificado REST interno é separado: script 09 cria CA/certificado para o Container acessar 172.31.255.1/rest.

O certificado público exportado inclui chave privada sem senha para que o Go consiga carregá-la. Ela fica somente na NAND, deve ser protegida e incluída no backup USB seguro.

## Imagem

- Plataforma linux/arm/v5.
- Imagem Docker scratch, sem shell nem gerenciador de pacotes.
- Serviço Go compilado estaticamente; painel administrativo embutido.
- CA bundle para validar TLS de Mercado Pago e InfinitePay.
- Importar TAR via WinBox e /container/add file=...; não compilar no roteador.
- Root-dir é extraído na NAND, contra a recomendação da MikroTik.

## Rede do Container

O template 08 prepara VETH 172.31.255.2/29 e bridge privada 172.31.255.1/29, NAT de saída e redirecionamento da API local. O template usa a LAN 192.168.88.1/24 vista no preflight anterior e exige WAN na interface list WAN. Conferir tudo antes; se a topologia atual divergir, ajustar o template.

No RouterOS 7.20.8, o template 18 usa /container/mounts add name=... e a propriedade mounts= (não mountlists=, introduzida depois). O estado e certificados são bind mounts na NAND; o TAR fica em root-dir. O template 19 inicia o Container após status=stopped.

O Container precisa:
- alcançar RouterOS REST por HTTPS na VETH;
- alcançar DNS e HTTPS de saída para api.mercadopago.com;
- receber clientes apenas na porta 8443 encaminhada do Hotspot;
- não expor shell, REST ou Winbox aos clientes.

## Variáveis do serviço

Use local-service/config.example.env. Valores reais são inseridos no WinBox, nunca no GitHub ou em conversa.

- Não usar Access Token Mercado Pago ou API Key InfinitePay no envlist; configurar o provedor pelo painel HTTPS /admin.
- DATA_ENCRYPTION_KEY: 32 bytes Base64 para AES-256-GCM. Backup protegido obrigatório.
- PORTAL_ORIGIN: https:// seguido do dns-name exibido em /ip cloud print.
- TLS_CERT_FILE=/certs/api.crt e TLS_KEY_FILE=/certs/api.key.
- ROUTEROS_REST_URL=https://172.31.255.1/rest.
- ROUTEROS_CA_FILE=/certs/router-ca.crt.
- ADMIN_PASSWORD: senha forte de 16+ caracteres.
- ADMIN_ALLOWED_CIDRS: IP/CIDR exclusivo de administração, nunca a rede Hotspot.

Antes da criação do Container, execute routeros/16-create-local-directories-template.rsc. Ele detecta flash/ e copia a pasta Hotspot atual para portal/ sem sobrescrever o original. Faça upload dos arquivos do projeto na cópia e use routeros/17-hotspot-html-directory-template.rsc para apontar html-directory.

## Ordem de implantação

1. Confirmar WAN/LAN, bridge, DHCP, rotas, DNS, interface list WAN e método de autenticação do provedor.
2. Fazer backup binário criptografado e cópia do estado atual para USB.
3. Confirmar prefixo NAND persistente e medir espaço.
4. Instalar primeiro o pacote extra container-7.20.8-arm.npk, correspondente ao RouterOS 7.20.8 e plataforma arm.
5. Ativar hotspot=yes, container=yes e scheduler=yes em device-mode com routeros/07; seguir o prompt de confirmação física (toque breve no RESET, sem segurar para reset de fábrica).
6. Criar diretórios rootfs, data e certs na NAND.
7. Depois de WAN/DNS, executar script 11 para NTP e fuso de São Paulo.
8. Executar script 12 para IP Cloud/ACME; aguardar certificado válido.
9. Executar script 13 para Hotspot HTTPS e login seguro.
10. Executar script 08 para VETH/NAT, depois scripts 09 e 10 para REST interno e usuário dedicado.
11. Exportar certificado público com script 14; copiar router-ca.crt para certs; configurar scheduler pelo script 15.
12. Importar imagem TAR ARMv5, criar mounts/envs e iniciar Container.
13. Configurar PORTAL_ORIGIN com o dns-name do IP Cloud e validar /healthz, API, CORS e Mercado Pago sandbox; configurar InfinitePay apenas se desejado e testar com transação real de baixo valor (não há sandbox).
14. Copiar portal para a pasta Hotspot, configurar html-directory e testar login, janela temporária de pagamento de 10 minutos, identificação real do dispositivo, Pix/Checkout e três sessões por notebook ligado por cabo.
15. Somente depois conectar o roteador Wi-Fi em modo AP/Bridge.

Procedimento de restauração detalhado em `docs/USB-BACKUP-RESTORE.md`.

## Backup USB

O backup deve conter:
- backup binário RouterOS criptografado;
- diretório hotspot-pix/data (state.json);
- diretório hotspot-pix/certs (inclui chave privada TLS e CA);
- cópia segura da DATA_ENCRYPTION_KEY e senhas de recuperação;
- portal Hotspot e arquivo login.html raiz, quando existir.

O script routeros/06-usb-backup-template.rsc é manual e exige ajustar o nome real do disco e o prefixo NAND. Não agendar até testar leitura, gravação e restauração. O backup binário é específico do dispositivo.

## Bloqueios físicos restantes

- pacote Container exato para RouterOS 7.20.8 e espaço após extração;
- confirmação de device-mode;
- prefixo NAND persistente e margem de espaço;
- topologia WAN/LAN real e ausência de conflito com VETH;
- IP administrativo separado dos clientes;
- certificado IP Cloud emitido, exportado e renovando;
- backup USB e restauração testados;
- homologação de Pix/chargeback, reboot, NTP e perda de energia.

Não declarar produção pronta nem aceitar pagamentos reais antes de todos os testes.


## InfinitePay webhook

O serviço inicia um listener HTTPS separado na porta 8444 que expõe somente a rota do webhook. O template RouterOS 08 encaminha WAN TCP/8444 para o Container. A URL padrão é PORTAL_ORIGIN com porta 8444 e caminho /api/v1/webhooks/infinitepay. Sem IP público alcançável (por exemplo, CGNAT), o webhook não chega e a confirmação depende do retorno do comprador ao portal. O backend sempre valida via /payment_check; o aviso recebido não libera acesso sozinho. A InfinitePay não oferece sandbox para o Checkout Integrado.
