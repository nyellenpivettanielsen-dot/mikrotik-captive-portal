# Serviço local Pix — protótipo experimental

API local em Go para o E50UG: cria cobrança Pix no Mercado Pago, consulta a aprovação server-side e, após aprovação, cria/renova usuário Hotspot por REST TLS. Também mantém vencimento absoluto de 24 horas e desabilita/desconecta sessões ao vencer.

**Ainda é experimental. Não instalar em produção nem usar Access Token real.** A imagem e o código passaram por CI, mas não foram executados no E50UG físico nem homologados com Mercado Pago.

## Funcionalidades do protótipo

- Pix fixo em R$ 15,00 (1500 centavos no servidor).
- QR Code e copia e cola retornados ao portal sem expor Access Token.
- Consulta do pagamento diretamente à API Mercado Pago.
- Senha do cliente cifrada em repouso com AES-256-GCM.
- Criação de usuário Hotspot após aprovação confirmada.
- Renovação com telefone e a mesma senha; se ainda estiver válido, soma 24h ao vencimento atual; se já venceu, inicia novo prazo de 24h.
- Vencimento absoluto persistido e rotina de desativação/desconexão.
- Polling de pedidos pendentes a cada 15 segundos, inclusive depois de reiniciar o serviço.
- Usuários preexistentes no RouterOS sem registro na base local são recusados para migração administrativa.

## Variáveis obrigatórias

- `MP_ACCESS_TOKEN`: token privado Mercado Pago; usar credenciais de teste.
- O formulário também exige CPF válido para identificação do pagador no Mercado Pago; o serviço não guarda o CPF no JSON local.
- `DATA_ENCRYPTION_KEY`: chave Base64 de 32 bytes para AES-256-GCM.
- `PORTAL_ORIGIN`: origem HTTPS exata do portal, sem barra final.
- `TLS_CERT_FILE` / `TLS_KEY_FILE`: certificado e chave privada do serviço local; ambos obrigatórios.
- `ROUTEROS_REST_URL`: URL HTTPS do RouterOS terminando em `/rest`.
- `ROUTEROS_USERNAME` / `ROUTEROS_PASSWORD`: usuário REST dedicado e restrito ao IP do container.
- `ROUTEROS_CA_FILE`: caminho opcional para CA confiável do certificado do roteador.
- `HOTSPOT_PROFILE`: perfil existente, padrão `plano-24h`.
- `PRICE_CENTS`: padrão 1500.
- `DATA_FILE`: padrão `/var/lib/hotspot/state.json`.\n- `ADMIN_PASSWORD`: senha exclusiva do painel, mínimo 16 caracteres.\n- `ADMIN_ALLOWED_CIDRS`: IP/CIDR administrativo permitido; nunca usar a rede de clientes inteira.
- `LISTEN_ADDR`: padrão `:8443`.

Gere a chave de cifragem fora do roteador com `openssl rand -base64 32`. Guarde-a junto com backup do banco, em local seguro. Sem ela, as senhas cifradas não podem ser recuperadas.

## Rotas

- `GET /healthz`
- `POST /api/v1/payments` com JSON `{"email":"cliente@example.com","phone":"+5551999999999","cpf":"52998224725","password":"senha-do-cliente"}`
- `GET /api/v1/payments/{id}`

O CPF é validado e enviado ao Mercado Pago para identificação do pagador, mas não é persistido no banco local. O preço é definido no servidor. O status nunca é aceito do navegador. O ID público é aleatório e deve ser tratado como segredo de consulta. O portal preenche o formulário de login quando o serviço confirma que o usuário foi provisionado.

## Build e CI

O CI executa verificação de sintaxe JS, formatação Go, testes, `go vet`, cross-build `linux/arm/v5` e construção de imagem OCI ARMv5 sem publicar em registry. O artefato CI tem retenção temporária de 7 dias.

Construir em computador de desenvolvimento, nunca no roteador:

```sh
docker buildx build --platform linux/arm/v5 -t hotspot-pix-local:dev --load .
```

## Limites críticos

- O E50UG usa EN7562CT e aceita apenas imagens arm32v5 no Container.
- A MikroTik recomenda armazenamento externo e desaconselha volumes de container na NAND interna de 128 MB. Este projeto não presume USB; só avançar se o preflight comprovar espaço seguro.
- O processo roda como root dentro do container para gravar no volume persistente. Isolar rede, revisar imagem e restringir o serviço.
- O usuário REST precisa de `read,write,api,rest-api`; `write` é uma permissão ampla. Restringir por IP de origem, firewall e `www-ssl available-from`.
- O JSON é protótipo, não banco transacional; não há limpeza/retention automatizada, cluster ou recuperação garantida após falha elétrica.
- O serviço mantém ledger de créditos de 24h por pagamento. Reembolso/chargeback detectado na consulta periódica remove somente o crédito revertido e recalcula a validade dos demais pagamentos.
- A troca de conta Mercado Pago é feita pelo painel local restrito; o token é validado e salvo cifrado. A chave AES e o arquivo state.json precisam entrar juntos no backup.
- Não habilitar container/device-mode nem configurar URL do portal antes de backup, preflight e teste físico.

Consulte `docs/LOCAL-CONTAINER-FEASIBILITY.md` e `docs/LOCAL-SERVICE-SECURITY.md`.
