# Segurança do serviço local ErnestoNet

O serviço roda no próprio E50UG. Não há backend de aplicação externo. State JSON, credenciais cifradas, root-dir e certificados ficam na NAND interna por requisito; USB é somente backup. A NAND contraria a recomendação MikroTik para volumes Container e exige medir margem livre e desgaste. Perda abrupta de energia pode corromper dados ainda em cache.

## Segredos

- Mercado Pago Access Token e InfinitePay API Key são mantidos somente no backend e cifrados com AES-256-GCM no state.json.
- Cada pedido guarda a credencial cifrada usada para criar a cobrança, para que troca de provedor/credencial não altere pedidos históricos.
- Senhas das contas e credenciais Hotspot são cifradas; `DATA_ENCRYPTION_KEY` deve ser 32 bytes aleatórios em Base64 e ter backup protegido.
- Não inserir token, API Key, senha, CPF ou dados de clientes no GitHub, HTML, JavaScript, URL ou logs.
- A API Key InfinitePay começa com `inchk_`, é enviada apenas no header `X-Api-Key` do backend e nunca vai para o navegador.

## Painel administrativo

`/admin` exige:
- HTTPS confiável;
- Basic Auth, usuário `ADMIN_USERNAME` e senha `ADMIN_PASSWORD`;
- allowlist `ADMIN_ALLOWED_CIDRS`, limitada a IP/CIDR administrativo;
- rate limit, CSP, no-store e validação Origin nos POSTs;
- validação do Access Token Mercado Pago em `/users/me`;
- gravação cifrada da credencial e ausência de segredo na resposta.

O painel mostra dados reais de cadastro e sessões RouterOS. Nome de dispositivo vem do nome salvo pelo cliente ou hostname DHCP. Se não houver informação, mostra “Não identificado pelo roteador”. Nunca inventa marca/modelo ou atribui dispositivo sem correspondência de sessão/conta.

## REST RouterOS

A conta REST dedicada requer `read,write,api,rest-api`; `write` é ampla e não limita a conta a Hotspot. Por isso:
- não usar grupo `full` nem a conta principal;
- restringir origem ao IP /32 do Container;
- habilitar somente `www-ssl` com certificado confiável;
- restringir `www-ssl available-from` e firewall ao Container;
- não expor REST, Winbox, SSH ou API à WAN ou à rede Hotspot;
- validar certificado TLS sempre.

## Portal e API local

O portal usa HTTPS do hostname IP Cloud/ACME. A API de clientes/admin usa HTTPS TCP/8443; o Walled Garden libera o IP local do MikroTik e a porta necessária para cadastro/consulta, além do domínio hospedado `*.infinitepay.io` para que o comprador consiga concluir o checkout após a janela temporária de 10 minutos. Nenhum domínio genérico de navegação ou banco é liberado. O navegador envia senha somente por HTTPS; a senha permanece em memória da página e não é salva em localStorage.

## Confirmação de pagamentos

### Mercado Pago
O backend consulta a API diretamente e valida ID do pagamento, referência externa, valor original e moeda BRL. O status enviado pelo navegador não é aceito como prova.

### InfinitePay
O Checkout gera link no servidor. O webhook não tem assinatura; portanto, o JSON recebido nunca libera acesso sozinho. O backend salva order_nsu, invoice_slug e transaction_nsu e confirma a transação no endpoint oficial `/payment_check`, validando `success`, `paid` e `amount` contra o pedido local. `paid_amount` pode incluir taxas e não substitui o valor original.

O listener HTTPS TCP/8444 expõe somente `POST /api/v1/webhooks/infinitepay`, separado da API geral 8443 e do painel administrativo. O template RouterOS 08 encaminha WAN TCP/8444 diretamente a esse listener. Se houver CGNAT ou ausência de IP público alcançável, o webhook não chega; o retorno do comprador ao portal envia os identificadores e o backend consulta `/payment_check`.

O Checkout InfinitePay não oferece sandbox. O primeiro teste exige compra real de baixo valor e autorização explícita. Cartão permanece habilitado mesmo quando Pix é habilitado. Quando um evento `refunded` é identificado, o pedido é sinalizado para revisão; eventos `canceled`/`payment_failed` não liberam acesso. A API Checkout não fornece consulta documentada que permita inferir com segurança o estorno a partir de um webhook unsigned. Não bloquear/liberar apenas por essa notificação.

Outros provedores exigem adaptadores específicos. Nunca tratar uma credencial genérica ou retorno de browser como confirmação universal.

## Persistência e backup

O JSON é gravado em arquivo temporário, sincronizado e renomeado atomicamente. Isso reduz corrupção parcial, mas não é banco transacional multi-arquivo. Backup deve incluir:
- backup binário RouterOS criptografado;
- state.json;
- certificados e chave privada TLS;
- cópia segura de `DATA_ENCRYPTION_KEY`;
- credenciais de recuperação.

O script `routeros/06-usb-backup-template.rsc` é manual e precisa ser adaptado ao nome do disco e caminho NAND.

## Riscos e validações restantes

- Container roda como root no ambiente Linux.
- NAND interna é usada apesar da recomendação MikroTik para armazenamento externo.
- Compatibilidade do pacote, espaço após extração e desgaste precisam ser medidos.
- Domínio/certificados, VETH, firewall, webhook público, allowlist e backup/restore precisam de homologação no E50UG físico.
- Testar Mercado Pago sandbox e InfinitePay com transação real de baixo valor antes de produção.
