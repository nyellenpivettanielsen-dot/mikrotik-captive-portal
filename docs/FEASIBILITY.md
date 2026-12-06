# Viabilidade — E50UG / RouterOS v7 / serviço local

## Decisão
O proprietário escolheu tentar um serviço local no E50UG, sem VPS e sem assumir uso de USB. O portal continua hospedado no Hotspot; uma aplicação Go em Container executa o fluxo de pagamento e conversa com o RouterOS por REST HTTPS.

## O que RouterOS faz nativamente
- Servir HTML/CSS/JS do Hotspot.
- Criar perfis e usuários Hotspot.
- Limitar sessões simultâneas com `shared-users=3`.
- Conceder Trial com `trial-uptime-limit=10m` e `trial-uptime-reset=1d`.
- Executar tarefas agendadas e scripts.
- Fazer chamadas HTTPS de saída com `/tool fetch`.
- Expor REST API pelo `www-ssl`, com autenticação Basic e certificado confiável.

## Serviço local ARMv5
O E50UG usa CPU EN7562CT, 512 MB RAM e 128 MB NAND. A documentação MikroTik informa que este processador aceita somente imagens arm32v5 no Container. O protótipo Go usa biblioteca padrão e build estático `GOARCH=arm GOARM=5 CGO_ENABLED=0`.

A MikroTik recomenda armazenamento externo e desaconselha volumes de container na NAND interna. Como este projeto não assume USB, a opção A só pode avançar se o preflight confirmar espaço suficiente com margem, pacote container compatível, tamanho da imagem e plano de recuperação. Não habilitar `container=yes` nem alterar `device-mode` antes disso.

## O que o protótipo faz
- Cria cobrança Pix de R$ 15,00 no Mercado Pago.
- Define expiração da cobrança em 30 minutos.
- Retorna QR Code e copia e cola ao portal sem revelar Access Token.
- Consulta status diretamente no Mercado Pago; o browser não pode declarar aprovação.
- Cifra a senha do Hotspot com AES-256-GCM antes de gravá-la no JSON local.
- Depois de aprovado, cria/atualiza usuário via REST HTTPS.
- Renova: soma 24 horas ao vencimento atual se ainda válido; se expirado, inicia 24 horas na nova aprovação.
- Rotina de 15 segundos consulta pagamentos pendentes e tenta provisionamento novamente.
- Rotina desabilita usuário e remove sessões ao alcançar o vencimento absoluto.

O portal possui interface de checkout, mas a URL da API permanece vazia e o botão desativado até validar HTTPS confiável no portal e na API, VETH, NAT, firewall e CORS. O serviço não inicia em HTTP e exige certificado/chave TLS.

## Limite do REST RouterOS
A REST API usa HTTP Basic e deve ser chamada somente pelo backend local, nunca por JavaScript público. A documentação informa que o REST não oferece CORS/preflight para uso direto do navegador. O serviço usa HTTPS com validação de certificado e usuário dedicado. A política `write` é ampla; restringir o usuário por IP /32, o serviço `www-ssl` por origem e firewall.

## Mercado Pago
A API exige Access Token privado e `X-Idempotency-Key`. O formulário recolhe e-mail, CPF, telefone e senha; CPF é enviado para identificação do pagador e não é persistido no JSON. O token permanece no ambiente do container.

A cobrança Pix expira em 30 minutos. A aprovação do pagamento não é suficiente para liberar o cliente até o provisionamento RouterOS concluir. Estornos/chargebacks ainda não revogam automaticamente acessos já provisionados.

## Tempo de acesso: 24 horas corridas
`session-timeout=1d` limita cada sessão, mas um usuário pode autenticar novamente. O protótipo usa timestamp absoluto persistido e worker que desabilita o usuário e desconecta sessões ao vencer. Renovação antecipada soma 24 horas ao vencimento existente. NTP, reboot, falha elétrica e concorrência precisam ser testados no equipamento.

## Trial e dispositivos
Trial é por dispositivo/MAC e o RouterOS cria usuário dinâmico `T-` por MAC. O limite de 10 minutos e reset de 1 dia são configuráveis, mas o Trial padrão é independente do clique de comprar Pix. Testar MAC randomization.

`shared-users=3` limita três sessões simultâneas com o mesmo usuário; não garante vínculo permanente a três MACs específicos.

## Persistência e riscos
- O banco atual é JSON atômico, não banco transacional; sem retenção automática, cluster ou recuperação garantida após queda de energia.
- A chave AES e o JSON precisam ser copiados juntos.
- O processo do container roda como root para gravar no volume persistente.
- O armazenamento NAND interno pode desgastar; medir espaço e escrita antes de qualquer instalação.
- Painel administrativo para troca de conta Mercado Pago ainda pendente.
- Migração de contas preexistentes exige processo administrativo.
- O protótipo não foi executado no E50UG físico.

## Fontes técnicas
- [hEX Refresh / E50UG](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)
- [RouterOS Containers](https://manual.mikrotik.com/docs/containers/)
- [RouterOS REST API](https://manual.mikrotik.com/docs/developer-guides/rest-api/)
- [HotSpot RouterOS](https://manual.mikrotik.com/docs/authentication-authorization-accounting/hotspot-captive-portal/)
- [Mercado Pago Pix](https://www.mercadopago.com.br/developers/pt/docs/checkout-api-payments/integration-configuration/integrate-pix)
