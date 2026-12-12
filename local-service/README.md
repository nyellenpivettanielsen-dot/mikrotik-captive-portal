# Serviço local Pix — protótipo experimental

Backend Go para rodar no Container ARMv5 do E50UG. O serviço fica dentro do MikroTik; não usa VPS ou banco externo. O estado JSON e os certificados ficam em diretórios persistentes da NAND, montados no Container. USB é reservado para backup.

**Ainda não está homologado em hardware. Não aceitar pagamentos reais.**

## Funcionalidades

- Pix fixo de R$ 15,00 (1500 centavos definidos no servidor).
- QR Code e Pix copia e cola.
- Consulta server-side ao Mercado Pago.
- Cadastro independente da compra por telefone, e-mail e senha; cadastro sozinho não libera internet.
- Login do cliente e painel com status do plano, vencimento, tempo restante, aparelhos e sessões ativas.
- Painel administrativo com lista de clientes, sessões atuais, histórico de pagamentos, bloqueio e liberação manual de 24 horas para contas vencidas.
- Senha do Hotspot cifrada em AES-256-GCM.
- Credencial Mercado Pago cifrada em estado local; cada pedido guarda a credencial usada para continuar consultando pagamentos antigos.
- Provisionamento após aprovação e vencimento absoluto de 24 horas.
- Ledger de créditos por pagamento: chargeback/reembolso detectado remove somente o crédito revertido e recalcula os créditos restantes.
- Worker de reconciliação e expiração.
- Limpeza de QR, e-mail e senha transitória depois de provisionar.
- Painel administrativo local `/admin`, com Basic Auth HTTPS, allowlist de IP e validação de novo Access Token.

## Variáveis do Container

Use `config.example.env` como referência. Valores reais são configurados localmente no WinBox, nunca no GitHub.

- `Access Token Mercado Pago`: token privado de teste na primeira inicialização. Depois de salvo cifrado em state.json, o serviço carrega o token do estado local.
- `DATA_ENCRYPTION_KEY`: Base64 de exatamente 32 bytes aleatórios para AES-256-GCM. Sem essa chave, senhas e tokens cifrados não podem ser recuperados.
- `PORTAL_ORIGIN`: origem HTTPS exata do portal, sem barra final.
- `TLS_CERT_FILE` / `TLS_KEY_FILE`: certificado e chave TLS do serviço.
- `ROUTEROS_REST_URL`: URL HTTPS do RouterOS terminando em `/rest`.
- `ROUTEROS_USERNAME` / `ROUTEROS_PASSWORD`: usuário REST dedicado, nunca o administrador principal.
- `ROUTEROS_CA_FILE`: CA que valida o certificado HTTPS do RouterOS.
- `HOTSPOT_PROFILE`: perfil Hotspot existente, padrão `plano-24h`.
- `PRICE_CENTS`: padrão 1500.
- `DATA_FILE`: padrão `/var/lib/hotspot/state.json`.
- `LISTEN_ADDR`: padrão `:8443`.
- `ADMIN_USERNAME`: usuário do painel (para a conta mestre, `ernestomasterbo`).
- `ADMIN_PASSWORD`: senha do painel, mínimo 11 caracteres; derivada com PBKDF2-HMAC-SHA256 (120 mil iterações) com salt aleatório em memória; não é persistida no arquivo de estado nem no repositório.
- `ADMIN_ALLOWED_CIDRS`: um ou mais IPs/CIDRs administrativos separados por vírgula. Nunca usar a rede dos clientes.

## Rotas públicas

- `GET /healthz`
- `POST /api/v1/payments` com email, telefone, CPF e senha.
- `POST /api/v1/payments/recover` recupera cobrança ativa após refresh usando telefone e senha; aplica rate limit por IP e telefone.
- `GET /api/v1/payments/{id}`

O CPF é validado e enviado ao Mercado Pago, mas não é persistido no JSON local. O preço e o estado do pagamento nunca são aceitos do navegador.

## Painel administrativo

- `GET /admin`: interface protegida por Basic Auth e allowlist CIDR.
- `GET /admin/api/status`: valida a credencial ativa e mostra apenas ID/apelido da conta.
- `GET /admin/api/overview`: clientes, conexões ativas e pagamentos.
- `POST /admin/api/accounts/block`: bloqueia e desconecta cliente.
- `POST /admin/api/accounts/release`: reativa cliente; se vencido, concede 24h de cortesia.
- `POST /admin/api/token`: valida o token novo em `/users/me`, cifra e salva no state.json.
- O token nunca é retornado ao navegador nem gravado em log.
- O acesso ao painel depende de IP administrativo dedicado, senha forte e HTTPS confiável.

O E50UG está em RouterOS 7.20.8: use a sintaxe de mounts nomeados do RouterOS 7.20 (propriedade mounts=). Não use mountlists=, que é a sintaxe de versões posteriores.

A reconciliação periódica consulta status do Mercado Pago, usa o timestamp real de aprovação para as 24h e reverte créditos em estornos/chargebacks; erros de consulta não são tratados como pagamento falho.

O CI executa sintaxe JavaScript (incluindo painel embutido), testes Go, go vet, cross-build linux/arm/v5 e exporta um TAR Docker para importação no RouterOS. O artefato temporário fica no GitHub Actions por 30 dias; ele não é um servidor de runtime.

## Build

Construir no computador de desenvolvimento, nunca no MikroTik:

```sh
docker buildx build --platform linux/arm/v5 -t hotspot-pix-local:dev --load .
```

O Dockerfile usa `scratch`, binário estático e CA bundle; não inclui shell ou gerenciador de pacotes.

## Limites críticos

- E50UG/EN7562CT aceita somente imagens arm32v5.
- A MikroTik recomenda disco externo para volumes Container e desaconselha NAND interna. Este projeto mantém root-dir e dados na NAND por requisito, o que exige medir espaço e aceitar risco de desgaste.
- O serviço roda como root dentro do Container para escrever no volume; rede deve ser isolada e portas expostas reduzidas ao mínimo.
- REST precisa de `read,write,api,rest-api`; `write` é amplo. Restringir por IP /32, firewall e certificado.
- JSON local tem gravação temporária, fsync e rename, mas não é banco transacional multi-arquivo.
- Reconciliação de reembolso/chargeback é periódica, não instantânea; testar estados reais Mercado Pago.
- O painel e o serviço ainda não foram executados no E50UG físico.
- Domínio/certificado público confiável, IP administrativo, VETH e regras de NAT ainda dependem da topologia real.

Consulte `docs/INTERNAL-NAND-DEPLOYMENT.md`, `docs/LOCAL-CONTAINER-FEASIBILITY.md` e `docs/LOCAL-SERVICE-SECURITY.md`.
