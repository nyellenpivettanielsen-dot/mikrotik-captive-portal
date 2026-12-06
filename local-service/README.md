# Serviço local Pix — protótipo experimental

Este serviço é um protótipo de API local para criar cobranças Pix Mercado Pago e consultar seu estado. Foi escrito somente com a biblioteca padrão Go para permitir compilação estática para `linux/arm/v5`, arquitetura exigida pelo EN7562CT do hEX Refresh.

## Estado e limitações

**Não instalar em produção.** Esta primeira etapa prova apenas o fluxo de criação/consulta Pix. Ainda NÃO cria usuário Hotspot, NÃO aplica vencimento de 24 horas, NÃO implementa renovação, NÃO tem painel administrativo de troca de conta e NÃO tem fluxo de cadastro/login de clientes. Não tratar status `approved` como liberação de acesso até concluir provisionamento server-side e testes de ponta a ponta.

## Configuração

Variáveis:
- `MP_ACCESS_TOKEN`: Access Token privado do Mercado Pago; nunca enviar ao browser ou Git.\n- `DATA_ENCRYPTION_KEY`: chave Base64 de 32 bytes para AES-256-GCM.\n- `ROUTEROS_REST_URL`: URL HTTPS do RouterOS terminando em `/rest`.\n- `ROUTEROS_USERNAME` / `ROUTEROS_PASSWORD`: usuário REST dedicado.\n- `ROUTEROS_CA_FILE`: CA confiável opcional para o certificado HTTPS do roteador.\n- `HOTSPOT_PROFILE`: perfil de usuário Hotspot existente; padrão `plano-24h`.
- `PORTAL_ORIGIN`: obrigatório; origem exata do portal, sem barra final.
- `PRICE_CENTS`: centavos; padrão 1500 (R$ 15,00).
- `DATA_FILE`: caminho persistente do arquivo de pedidos; padrão `/var/lib/hotspot/orders.json`.
- `LISTEN_ADDR`: padrão `:8080`.

Rotas:
- `GET /healthz`
- `POST /api/v1/payments` com JSON `{"email":"cliente@example.com","phone":"+5551999999999","password":"senha-do-cliente"}`
- `GET /api/v1/payments/{id}`

A imagem final inclui o bundle de certificados raiz para HTTPS de saída e exige PORTAL_ORIGIN explícito. A API devolve QR Code e estado sem expor o Access Token. A senha do cliente é cifrada em repouso e usada para criar/renovar a conta Hotspot somente após aprovação consultada no Mercado Pago. O serviço calcula vencimento absoluto, atualiza o perfil e desabilita/desconecta ao vencer. O ID público é aleatório e deve ser tratado como segredo de consulta. A confirmação é consultada diretamente na API Mercado Pago pelo serviço, nunca aceita do navegador.

## Build

O CI valida testes, sintaxe, cross-build e geração de um OCI ARMv5 sem publicar imagem. O artefato é temporário (7 dias). Construir em computador de desenvolvimento, não no roteador:

```sh
docker buildx build --platform linux/arm/v5 -t hotspot-pix-local:dev --load .
```

O Dockerfile usa uma etapa de build no host e uma imagem final `scratch` com binário estático. Validar a arquitetura do manifesto antes de tentar importar no RouterOS.

## Armazenamento e risco de NAND

O arquivo JSON é gravado atomicamente, mas continua sujeito a corrupção por perda de energia e não é um banco transacional. O processo roda como root dentro do container nesta fase para conseguir gravar no volume persistente; isso aumenta o impacto potencial de uma falha e exige imagem mínima, rede isolada e auditoria. A escrita ocorre na criação e em mudanças de estado. A NAND interna de 128 MB não é armazenamento recomendado para containers pela MikroTik. Medir espaço livre, tamanho da imagem, memória e comportamento de escrita; não habilitar containers sem backup e plano de recuperação.

## Próximos bloqueios

1. Validar pacote container disponível para a versão RouterOS instalada e espaço livre real.
2. Validar imagem arm32v5 e tamanho final.
3. Definir rede isolada e regras de firewall; não publicar a porta 8080 na WAN.
4. Definir autenticação, proteção contra abuso e HTTPS/origem do portal.
5. Implementar armazenamento durável com recuperação após reboot.
6. Integrar criação/consulta ao provisionamento Hotspot por uma identidade RouterOS de privilégio mínimo e canal TLS validado.
7. Implementar validade absoluta de 24h, renovação idempotente e painel administrativo seguro.
8. Homologar com credenciais de teste do Mercado Pago.

## Segurança

- Nunca usar `Access Token` de produção neste protótipo.
- Não registrar corpo completo de requisições, tokens ou dados de clientes.
- Não confiar em preço/status enviados pelo browser.
- Não expor REST/Winbox/SSH ou a API local na interface WAN.
- O rate limiter em memória é apenas uma proteção inicial e reinicia com o processo.
- Configure `PORTAL_ORIGIN` para a origem exata; não usar wildcard.
