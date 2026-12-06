# Implantação integral no E50UG — armazenamento interno

## Decisão solicitada

O serviço, o portal, a base de clientes, as credenciais cifradas e os certificados ficarão no próprio E50UG. O USB será usado exclusivamente para backup. Não haverá VPS, banco remoto ou serviço de aplicação externo.

## Aviso técnico obrigatório

O E50UG (EN7562CT) suporta somente imagens Container arm32v5. A MikroTik recomenda fortemente disco externo para volumes de Container e diz para evitar o armazenamento interno. Portanto, esta implantação na NAND é uma exceção à recomendação oficial, assumida porque o requisito do projeto proíbe usar USB para os dados de execução.

O diagnóstico conhecido encontrou 128 MB NAND e aproximadamente 104,4 MB livres. A imagem de CI é pequena (scratch, sem shell), mas o tamanho do pacote Container, a extração real, os certificados, o banco de dados e a margem para atualizações precisam ser medidos no aparelho. **Não iniciar a instalação se o RouterOS não mantiver uma margem livre segura após a extração.** Não há como garantir vida útil da NAND ou ausência de desgaste.

Fontes oficiais:
- https://manual.mikrotik.com/docs/containers/
- https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh

## Onde cada coisa ficará

| Item | Local |
|---|---|
| RouterOS e configuração Hotspot | NAND interna |
| Arquivos do portal Hotspot | NAND interna |
| Container root-dir (binário Go + CA bundle) | NAND interna |
| Estado JSON, contas, grants e tokens cifrados | NAND interna |
| Certificados e chave TLS do serviço | NAND interna |
| Backup binário RouterOS + estado + certificados | USB, somente backup |

A imagem é construída no computador de desenvolvimento e importada como arquivo OCI/TAR via WinBox. Não compilar no roteador.

## Layout planejado

Criar somente depois de conferir a lista real de arquivos e o prefixo persistente do NAND:

```text
hotspot-pix/
  rootfs/       # root-dir do Container
  data/         # state.json persistente, montado em /var/lib/hotspot
  certs/        # api.crt, api.key e router-ca.crt, montado em /certs
```

Se o equipamento mostrar uma pasta `flash`, os dados persistentes precisam ficar dentro dela, pois em alguns RouterOS tudo fora de `flash` é RAM disk e se perde no reboot. Não presumir o prefixo: confirmar em `/file print detail`.

## Imagem

- Plataforma: `linux/arm/v5`.
- Imagem Docker `scratch`, sem shell e sem gerenciador de pacotes.
- Serviço Go compilado estaticamente.
- CA bundle incluído para validar TLS do Mercado Pago.
- HTML do painel administrativo embutido no binário.

Importar o TAR usando `/container/add file=...`, não `remote-image`. Isso evita download/extract temporário de registry no roteador. Mesmo assim, o root-dir será extraído na NAND, contra a recomendação de armazenamento da MikroTik.

Templates preparados: routeros/08-container-network-template.rsc (VETH, NAT e API local), routeros/09-rest-certificate-template.rsc (CA interna REST) e routeros/10-rest-user-template.rsc (usuário REST e serviços). São modelos de configuração, não foram executados; validar a topologia antes.

## Rede do Container

O desenho usa uma VETH isolada e uma bridge privada. O container precisa:
- alcançar o RouterOS em HTTPS/REST;
- alcançar DNS e HTTPS de saída para `api.mercadopago.com`;
- receber apenas tráfego de API redirecionado especificamente do Hotspot;
- não expor shell, REST ou Winbox aos clientes.

Os IPs e as regras finais não estão fixados aqui porque ainda precisam ser comparados com a bridge, as rotas, a rede do provedor e o endereçamento efetivo do equipamento. Não executar endereços de exemplo se houver conflito.

## Variáveis do serviço

O modelo completo está em `local-service/config.example.env`. Valores reais são inseridos no WinBox, nunca no GitHub ou em conversa.

- `MP_ACCESS_TOKEN`: obrigatório somente na primeira inicialização; fica cifrado em `state.json` e pode ser alterado no painel.
- `DATA_ENCRYPTION_KEY`: chave AES-256-GCM. Não perder. Backup deve incluir esta chave de forma protegida.
- `ADMIN_PASSWORD`: senha administrativa forte, 16+ caracteres.
- `ADMIN_ALLOWED_CIDRS`: IP /32 ou rede administrativa dedicada. Nunca permitir toda a rede de clientes.
- `PORTAL_ORIGIN`: domínio HTTPS exato do portal.
- Certificado público obtido pelo RouterOS IP Cloud + ACME DNS-01. O certificado é usado no Hotspot e exportado para a API Container; o refresh diário reinicia o Container somente quando o fingerprint mudar.

## Ordem de implantação

1. Confirmar portas, bridge, DHCP, rotas, WAN e método de autenticação do provedor.
2. Fazer backup binário criptografado e cópia do estado atual.
3. Confirmar o diretório NAND persistente e medir espaço livre.
4. Obter o pacote Container exatamente compatível com RouterOS instalado.
5. O preflight anterior mostrou device-mode=home, que desabilita Hotspot e Container. Depois do backup, habilitar somente hotspot=yes, container=yes e scheduler=yes em uma única alteração, usando routeros/07-enable-required-device-mode.rsc.
6. Confirmar fisicamente dentro de 5 minutos desligando e religando a alimentação; reboot normal cancela a alteração. Depois conferir /system device-mode print.
7. Instalar o pacote Container exatamente compatível e importar o arquivo OCI/TAR ARMv5, extrair para root-dir interno e medir o espaço após extração.
7. Criar VETH/bridge isolada, mounts e variáveis protegidas.
8. Iniciar serviço e validar /healthz, REST TLS e Mercado Pago com credenciais de teste.
9. Instalar portal Hotspot e testar tudo por notebook ligado por cabo.
10. Só depois conectar o roteador Wi-Fi em modo AP/Bridge.

Ajuste de horário: depois de WAN/DNS, execute routeros/11-time-sync-template.rsc e confirme sincronização NTP antes de testar validade de 24 horas.

## Backup USB

O backup deve conter:
- backup binário RouterOS com senha forte;
- diretório `hotspot-pix/data` (estado JSON);
- diretório `hotspot-pix/certs` (inclui chave privada TLS);
- cópia segura da `DATA_ENCRYPTION_KEY` e das senhas de recuperação.

O backup binário é específico do dispositivo e deve ser criptografado. Ele não substitui a cópia dos arquivos persistentes do Container. Não colocar o USB como root-dir nem como volume de execução.

O nome do disco USB e o prefixo persistente devem ser confirmados no aparelho antes de automatizar cópias. O script `routeros/06-usb-backup-template.rsc` é um modelo manual; não agendar até testar leitura, gravação e restauração.

## Bloqueios que só podem ser resolvidos no equipamento

- espaço real depois de instalar o pacote Container e extrair a imagem;
- compatibilidade exata do pacote Container com RouterOS 7.20.8;
- ativação de hotspot=yes, container=yes e scheduler=yes no device-mode home, com confirmação física;
- prefixo persistente da NAND;
- IPs de WAN/LAN/VETH e firewall sem conflito;
- certificado válido e domínio que os clientes consigam resolver;
- IP de administração separado dos clientes;
- backup e restauração testados no USB real.

O código pode estar pronto, mas estes fatos físicos não podem ser simulados pelo GitHub. Não declarar produção pronta antes de validá-los.
