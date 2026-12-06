# Estado de implementação

## Definido
- E50UG / RouterOS v7.
- Somente NAND interna; sem USB, container, VPS ou banco externo.
- R$ 15,00 / 24 horas.
- Até 3 sessões simultâneas por usuário.
- Sem limite de banda imposto pelo perfil.
- Trial pretendido de 10 minutos com reset de 1 dia.
- Mercado Pago com troca de conta no painel administrativo (requisito pendente de implementação segura).
- GitHub para versionamento; operação do Hotspot independente do GitHub.

## Criado nesta branch
- `routeros/00-preflight.rsc`: diagnóstico somente leitura.
- `routeros/01-hotspot-profile.rsc`: perfil idempotente de três sessões.
- `config/config.example.rsc`: parâmetros ilustrativos, sem segredo.
- `docs/FEASIBILITY.md`: limitações e requisitos de segurança.

## Ainda não implementado
- Tela final do portal integrada ao template Uvatis.
- Trial ligado ao evento “solicitar Pix”.
- Criação e consulta automática de Pix em fluxo de cliente.
- Armazenamento seguro do Access Token e troca de conta MP.
- Provisionamento automático após confirmação.
- Expiração por timestamp absoluto e renovação transacional.
- Testes no E50UG real.

## Bloqueio técnico explícito
Não existe backend HTTP de aplicação no RouterOS nativo. A REST API RouterOS não pode ser usada diretamente pelo browser por falta de CORS/preflight e porque credenciais não podem ser expostas. O fluxo Pix automático de produção permanece bloqueado até existir mecanismo seguro de acionamento/execução compatível com a restrição “somente RouterOS nativo”.
