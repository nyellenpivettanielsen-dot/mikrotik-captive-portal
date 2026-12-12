# Painel administrativo Mercado Pago — implementação

## Estado

O painel está implementado no backend local e embutido no binário Go. Rota: /admin. Não é hospedado fora do E50UG.

## Proteções

- HTTPS obrigatório, com certificado confiável.
- Basic Auth; usuário fixo admin e senha configurada por ADMIN_PASSWORD (mínimo 16 caracteres).
- Allowlist de IP/CIDR configurada por ADMIN_ALLOWED_CIDRS; rede de clientes não deve constar.
- Rate limit por IP.
- CSP, X-Frame-Options, no-store e no-referrer.
- POST exige Origin igual à origem HTTPS do próprio painel.
- Access Token nunca é retornado ao browser ou escrito em logs.
- Token é validado diretamente no endpoint Mercado Pago /users/me antes de salvar.
- Token atual é cifrado com AES-256-GCM no state.json.

## Rotas

- GET /admin — interface HTML embutida.
- GET /admin/api/status — valida credencial atual e retorna ID/apelido da conta e preço.
- POST /admin/api/token — recebe Access Token por HTTPS, valida, cifra e persiste.

## Troca de credencial e pedidos antigos

Cada pedido guarda a credencial Mercado Pago cifrada e o ID da conta que o criou.
- Se o token novo pertence à mesma conta, o serviço atualiza atomicamente a credencial cifrada dos pedidos ainda em reconciliação.
- Se o token novo pertence a outra conta, os pedidos antigos continuam usando a credencial antiga cifrada.
- Não revogar o token antigo da conta anterior enquanto existirem cobranças ou janela de reconciliação pendentes. Se a conta antiga for encerrada, o serviço pode perder a capacidade de detectar estornos/chargebacks antigos.

## Configuração obrigatória

- ADMIN_PASSWORD: senha longa e exclusiva; não colocar no GitHub.
- ADMIN_ALLOWED_CIDRS: IP /32 ou segmento de gestão dedicado; não incluir a rede Hotspot.
- DATA_ENCRYPTION_KEY: backup protegido obrigatório. Sem ela, tokens e senhas cifrados não podem ser recuperados.
- Certificado TLS do painel/API precisa ser confiável nos dispositivos administrativos.

## Validação restante

O painel foi compilado e tem testes de unidade para store e allowlist, mas ainda precisa de teste físico no E50UG: IP real visto pelo Container após NAT, HTTPS, senha, bloqueio fora da allowlist, rotação de token de mesma conta e troca para conta diferente.
