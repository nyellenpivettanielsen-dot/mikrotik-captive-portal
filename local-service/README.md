# ErnestoNet — serviço local de pagamentos e Hotspot

Backend Go para o Container ARMv5 do MikroTik E50UG. Portal, backend, cadastro, estado, credenciais cifradas e certificados ficam no próprio roteador. Não usa VPS nem banco de aplicação externo. A NAND é usada por requisito do projeto e o USB fica reservado a backup.

**Status: código em integração e ainda não homologado no E50UG físico. Não ativar cobranças reais antes de concluir os testes de aceitação.**

## Funcionalidades no código

- Plano fixo configurável por `PRICE_CENTS` (padrão R$ 15,00) com 24 horas corridas após aprovação.
- Cadastro obrigatório com nome completo, telefone, e-mail e senha; cadastro não libera internet.
- Até três MACs persistentes por conta e até três sessões simultâneas; o MAC e o IP vêm da sessão ativa observada no RouterOS.
- Painel do cliente com validade, tempo restante e aparelhos; painel administrativo com clientes, pagamentos e sessões atuais.
- Identificação do dispositivo por nome escolhido pelo cliente ou hostname DHCP real. Se o RouterOS não fornecer nome, o painel informa que não foi identificado; nunca inventa fabricante/modelo.
- Mercado Pago: cria cobrança Pix, apresenta QR/copia e cola e consulta o pagamento pela API server-side, conferindo referência, valor e moeda.
- InfinitePay Checkout Integrado: cria link de pagamento, recebe webhook em listener HTTPS isolado e confirma cada aviso no `/payment_check` da InfinitePay antes de provisionar. O retorno do checkout também pode disparar a confirmação.
- Seleção do provedor ativo pelo painel administrativo. Credenciais ficam cifradas com AES-256-GCM no estado local e cada pedido preserva a credencial usada.
- Provisionamento no RouterOS somente após confirmação server-side; pagamento pendente, recusado, vencido ou não confirmado não libera usuário Hotspot.
- Ledger de créditos de 24h, renovação, expiração automática, reconciliação do Mercado Pago e tratamento de estorno conforme capacidade de cada provedor.
- Janela de acesso temporário de 10 minutos por MAC para o cliente abrir o portal e concluir o pagamento. Não é degustação, plano gratuito nem comprovante de pagamento.
- Painel administrativo protegido por HTTPS, Basic Auth, allowlist CIDR e rate limit.

## Provedores e limites de confirmação

### Mercado Pago
A configuração é validada no painel por `/users/me`. O backend consulta o pagamento no servidor e confere ID, referência externa, BRL e valor original. O browser nunca define o status.

### InfinitePay
Na conta InfinitePay, ative “Habilitar checkout integrado” em Configurações do Checkout. Depois configure a InfiniteTag/handle e a API Key `inchk_...` no painel. O link usa pedido único e validade de 35 minutos. O webhook não possui assinatura; por isso, o backend não confia no JSON recebido e exige confirmação no endpoint oficial `/payment_check`, conferindo `success`, `paid` e `amount` com o pedido local. `paid_amount` pode ser maior por taxas e não substitui a conferência de `amount`.

O Checkout Integrado InfinitePay não oferece sandbox e não permite desligar totalmente cartão: o Pix pode ser habilitado, mas o cartão permanece disponível segundo a documentação do provedor. O primeiro teste precisa ser uma transação real de baixo valor. O webhook usa HTTPS público na porta 8444 e um listener isolado que só expõe a rota de notificação. Se a conexão do roteador estiver sob CGNAT ou sem encaminhamento público, o webhook não chegará; nesse caso, o cliente precisa retornar ao portal após pagar para que o backend confirme a transação. Quando o provedor envia um evento `refunded`, o pedido é sinalizado para revisão administrativa. Eventos `canceled`/`payment_failed` não liberam acesso. A API Checkout não oferece consulta documentada que diferencie com segurança estorno de pagamento pendente; não há reversão automática InfinitePay.

Outros gateways não são intercambiáveis por uma chave genérica: cada um exige um adaptador específico de criação, consulta e reversão. O código atual inclui Mercado Pago e InfinitePay; novos provedores precisam de implementação e testes próprios.

## Variáveis do Container

Use `config.example.env` como referência. Segredos reais são configurados no WinBox ou no painel; nunca os commite no GitHub.

- `DATA_ENCRYPTION_KEY`: Base64 de exatamente 32 bytes aleatórios para AES-256-GCM. Sem essa chave, senhas e tokens cifrados não podem ser recuperados.
- `PORTAL_ORIGIN`: origem HTTPS exata do portal, sem barra final.
- `TLS_CERT_FILE` / `TLS_KEY_FILE`: certificado e chave TLS do serviço.
- `ROUTEROS_REST_URL`, `ROUTEROS_USERNAME`, `ROUTEROS_PASSWORD`, `ROUTEROS_CA_FILE`: acesso REST HTTPS dedicado ao RouterOS.
- `HOTSPOT_PROFILE`: perfil Hotspot existente, padrão `plano-24h`.
- `PRICE_CENTS`: padrão 1500.
- `DATA_FILE`: padrão `/var/lib/hotspot/state.json`.
- `LISTEN_ADDR`: API local em `:8443`.
- `INFINITEPAY_WEBHOOK_URL`: opcional; padrão `PORTAL_ORIGIN:8444/api/v1/webhooks/infinitepay`. Deve ser HTTPS público e encaminhado ao listener isolado.
- `ADMIN_USERNAME` (padrão `ernestomasterbo`), `ADMIN_PASSWORD`, `ADMIN_ALLOWED_CIDRS`: credenciais e IPs/CIDRs administrativos. Nunca use a rede inteira dos clientes.

## Rotas

- `GET /healthz`
- `GET /api/v1/config`
- `POST /api/v1/accounts/register` e `POST /api/v1/accounts/dashboard`
- `POST /api/v1/payments`, `POST /api/v1/payments/recover`, `GET /api/v1/payments/{id}`
- `POST /api/v1/payments/infinitepay/confirm` (retorno do checkout)
- Listener HTTPS isolado `:8444`: `POST /api/v1/webhooks/infinitepay` somente
- `GET /admin` e APIs protegidas de status, configuração, clientes, sessões e pagamentos.

CPF é exigido pelo fluxo Mercado Pago, validado no servidor e não persistido. InfinitePay Checkout usa o nome, telefone e e-mail do cadastro.

## Build e limites

Build fora do roteador:

```sh
docker buildx build --platform linux/arm/v5 -t ernestonet:dev --load .
```

A imagem é `scratch`, binário estático e CA bundle; sem shell ou gerenciador de pacotes. O CI verifica sintaxe JS, testes Go, race detector, go vet, cross-build ARMv5 e construção do TAR Docker.

- E50UG/EN7562CT aceita imagens arm32v5.
- A MikroTik recomenda disco externo para volumes Container e desaconselha NAND interna. A instalação na NAND é uma exceção ao recomendado e deve parar se não houver margem livre segura.
- O serviço Container usa REST com permissões amplas de escrita; restringir por IP, firewall e certificado.
- O JSON local usa gravação atômica, mas não é banco transacional multi-arquivo.
- O webhook InfinitePay depende de conectividade pública de entrada; CGNAT impede esse caminho.
- Nenhum teste automatizado substitui teste real do E50UG, certificados, operadora, DHCP, Hotspot, pagamento e restauração USB.

Consulte `docs/DEPLOYMENT.md`, `docs/ACCEPTANCE-TESTS.md`, `docs/LOCAL-SERVICE-SECURITY.md` e `docs/USB-BACKUP-RESTORE.md`.
