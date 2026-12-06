# Implantação controlada no E50UG

## Estado
Não instalar em produção ainda: cobrança automática e vencimento absoluto por pagamento não estão implementados.

## Diagnóstico obrigatório
1. Faça backup no Winbox.
2. Execute routeros/00-preflight.rsc.
3. Confirme versão RouterOS, espaço livre e nomes dos perfis.
4. Remova dados pessoais/MACs/IPs públicos antes de compartilhar a saída.

## Portal
Copie hotspot/login.html, hotspot/md5.js e hotspot/css/style.css para a pasta Hotspot, preservando a estrutura. O arquivo md5.js é necessário para CHAP. Confirme o método de autenticação atual antes de alterar qualquer perfil.

## Trial
1. Identifique o perfil usado pelo Hotspot.
2. Edite hsProfile em routeros/02-trial-profile.rsc.
3. Execute o script.
4. Inclua trial em login-by manualmente, preservando os métodos existentes.
5. Teste em dispositivo de laboratório; Trial é associado ao MAC e MAC aleatório pode afetar reincidência.

## Perfil comercial
routeros/01-hotspot-profile.rsc cria plano-24h com shared-users=3, session-timeout=1d e sem rate-limit. session-timeout encerra uma sessão; não é expiração absoluta desde o pagamento. limit-uptime=1d também não representa 24 horas corridas.

## Segurança
Siga routeros/04-admin-security-template.rsc. Crie e teste novo administrador antes de desativar admin. Não coloque tokens ou senhas em HTML, JS, arquivos versionados ou histórico de terminal.

## Mercado Pago
Integração automática de produção ainda não existe. O RouterOS nativo não fornece backend HTTP de aplicação para o browser. Não chamar REST RouterOS pelo JavaScript público: credenciais ficariam expostas e CORS/preflight não é suportado. Não confie em status informado pelo navegador.

## Critérios para produção
- Mecanismo seguro de acionamento de pagamento e confirmação server-side.
- Idempotência de cobrança e provisionamento.
- Access Token armazenado sem exposição.
- Persistência de vencimento absoluto, sincronização NTP e recuperação após reboot.
- Renovação sem duplicar cobrança/usuário.
- Teste de 4º dispositivo, Trial e MAC randomization.
- Backup e rollback.
