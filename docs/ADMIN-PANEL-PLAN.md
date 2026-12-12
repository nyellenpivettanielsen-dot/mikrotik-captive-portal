# Painel administrativo ErnestoNet

## Estado

Painel implementado no backend local e embutido no binário Go. Rota: `/admin`; não é hospedado fora do E50UG.

## Proteções

- HTTPS obrigatório.
- Basic Auth; usuário configurável por `ADMIN_USERNAME` e senha `ADMIN_PASSWORD`, derivada com PBKDF2-HMAC-SHA256 e salt aleatório.
- Allowlist `ADMIN_ALLOWED_CIDRS`, limitada à rede administrativa; nunca incluir a rede de clientes.
- Rate limit, CSP, X-Frame-Options, no-store e no-referrer.
- POST exige Origin igual à origem HTTPS do próprio painel.
- Credenciais de pagamento cifradas com AES-256-GCM; segredos nunca retornam ao navegador ou logs.

## Dados reais exibidos

- Clientes: nome completo informado no cadastro, telefone, e-mail, situação, vencimento e número de aparelhos.
- Conectados: nome do aparelho salvo pelo cliente ou hostname DHCP real; conta responsável, e-mail, IP, MAC, tempo conectado e método de autenticação.
- Se o roteador não fornecer hostname e o cliente não tiver nomeado o aparelho, o painel mostra “Não identificado pelo roteador”. Não infere marca/modelo nem inventa proprietário.
- Pagamentos: cliente, telefone, provedor, status, valor, criação, aprovação e provisionamento.
- Sessões temporárias de pagamento são identificadas como temporárias e não são atribuídas a uma conta paga.

## Provedores de pagamento

- Mercado Pago: Access Token validado no endpoint `/users/me`, cifrado e persistido; seleção ativa pelo painel.
- InfinitePay: InfiniteTag e API Key `inchk_` cifradas e persistidas; o Checkout é selecionado como provedor ativo após salvar.
- O provedor salvo por último fica ativo para novas cobranças; cada pedido mantém sua própria credencial cifrada para a reconciliação histórica.
- InfinitePay não oferece sandbox para o Checkout. O painel salva a chave sem criar cobrança; a validação real exige transação baixa.
- InfinitePay webhook é unsigned: o backend consulta `/payment_check` antes de liberar. Avisos de estorno/cancelamento são sinalizados para revisão e não alteram acesso sozinhos.

## Rotas

- GET /admin — interface HTML embutida.
- GET /admin/api/status — valida credencial Mercado Pago e retorna ID/apelido da conta.
- GET /admin/api/payment-config — provedor ativo, estado das configurações e URL do webhook.
- GET /admin/api/overview — clientes, conexões ativas e pagamentos.
- POST /admin/api/token — valida, cifra e ativa Mercado Pago.
- POST /admin/api/infinitepay — cifra e ativa InfinitePay.
- POST /admin/api/accounts/block — bloqueia usuário RouterOS e desconecta sessões.
- POST /admin/api/accounts/release — reativa conta; se vencida, concede 24 horas administrativas.

## Configuração obrigatória

- ADMIN_PASSWORD: senha forte e exclusiva.
- ADMIN_ALLOWED_CIDRS: IP /32 ou segmento de gestão dedicado.
- DATA_ENCRYPTION_KEY: backup protegido obrigatório; sem ela, credenciais e senhas cifradas não podem ser recuperadas.
- Certificado TLS confiável.
- Para InfinitePay, porta TCP/8444 pública encaminhada ao listener exclusivo do webhook. CGNAT impede notificação de entrada; retorno do comprador ao portal continua sendo alternativa de confirmação.

## Validação restante

Homologar fisicamente no E50UG: IP visto pelo Container após NAT, HTTPS, Basic Auth, allowlist, leitura de sessões RouterOS, bloqueio/liberação, rotação de credenciais, Mercado Pago sandbox, InfinitePay com compra real baixa, webhook/CGNAT e restauração USB.
