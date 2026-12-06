# MikroTik Hotspot Pix — E50UG (RouterOS v7)

Projeto baseado no template visual Uvatis, adaptado como plano de desenvolvimento para o MikroTik E50UG (hEX Refresh).

## Requisitos definidos

- Equipamento: MikroTik E50UG, RouterOS v7.
- Hospedagem do portal: NAND interna (128 MB), sem VPS ou banco externo; serviço local experimental em Container ARMv5, sem assumir uso de USB.
- Velocidade: sem limite configurado pelo projeto.
- Plano: R$ 15,00 por 24 horas corridas, sujeito à implementação do mecanismo de expiração.
- Até 3 dispositivos simultâneos por usuário.
- Trial pretendido: 10 minutos, sujeito à validação de reincidência e ao desenho de autenticação.
- Pagamento: Pix Mercado Pago.
- Repositório: código e versionamento; não é dependência do serviço em produção.

## Estado técnico — leia antes de instalar

Este repositório está em desenvolvimento. **Ainda não é um sistema de cobrança pronto para produção.**

O RouterOS nativo pode hospedar arquivos, executar scripts, chamar serviços HTTPS com `/tool fetch` e administrar usuários Hotspot. Porém, ele não oferece um backend HTTP de aplicação para receber formulários arbitrários do portal, manter sessões de pagamento e devolver respostas dinâmicas. A REST API do RouterOS também não deve ser chamada diretamente pelo JavaScript público: isso exigiria expor credenciais administrativas no navegador, e a documentação informa que a REST API não fornece CORS/preflight para esse uso.

Por isso, o fluxo integral automático — cliente gera Pix, recebe QR Code, o roteador consulta a aprovação e libera o usuário — **não pode ser considerado seguro e implementado apenas com HTML/JS público + RouterOS nativo**, sem uma camada autenticada de execução. Não colocaremos Access Token do Mercado Pago nem credenciais REST no portal.

Foi escolhida a tentativa de um serviço local dentro do E50UG, sem VPS. O repositório agora contém um protótipo Go para linux/arm/v5 que cria cobranças Pix e consulta status no Mercado Pago. O protótipo ainda não provisiona usuários, não aplica vencimento absoluto e não inclui painel administrativo. A CPU EN7562CT restringe imagens a arm32v5; a MikroTik recomenda armazenamento externo e desaconselha volumes na NAND. Não habilitar containers antes de verificar espaço livre, pacote e tamanho da imagem. Consulte docs/LOCAL-CONTAINER-FEASIBILITY.md e local-service/README.md.

## Estrutura

- `docs/FEASIBILITY.md`: limites, decisões e arquitetura.\n- `docs/LOCAL-CONTAINER-FEASIBILITY.md`: compatibilidade ARMv5 e NAND.\n- `docs/LOCAL-SERVICE-SECURITY.md`: segredos, REST e rede.\n- `local-service/README.md`: serviço Pix local e build.
- `routeros/00-preflight.rsc`: diagnóstico somente leitura.
- `routeros/01-hotspot-profile.rsc`: criação idempotente do perfil de 3 sessões, sem limite de banda.
- `config/config.example.rsc`: exemplo sem credenciais reais.

## Antes de executar

1. Faça backup em Winbox ou execute `/export file=before-hotspot-pix`.
2. Confirme RouterOS v7 e espaço livre com `/system resource print`.
3. Leia os comentários dos scripts.
4. Execute primeiro apenas `routeros/00-preflight.rsc`.
5. Não habilite REST/HTTP para a rede de clientes.
6. Nunca comite tokens, senhas, dados de clientes ou exports completos do roteador.

## Semântica de 24 horas

`session-timeout=1d` encerra uma sessão após 24 horas; não representa, por si só, expiração de uma assinatura a partir do instante do pagamento. `limit-uptime=1d` mede tempo acumulado de utilização e também não equivale a 24 horas corridas. O mecanismo definitivo precisa guardar e validar um vencimento absoluto, com tratamento de fuso horário, reinicialização e persistência.

## Segurança

- Troque qualquer senha que tenha sido compartilhada em conversas ou repositórios.
- Use HTTPS com certificado confiável para qualquer serviço de administração.
- Mantenha Winbox/SSH/REST restritos à LAN administrativa ou VPN.
- Não exponha a REST API ao Wi-Fi de clientes.
- Use credenciais de produção do Mercado Pago somente em armazenamento protegido no roteador, nunca em HTML, JavaScript ou GitHub.
- Teste em ambiente isolado antes de ativar pagamentos reais.

## Referências

- [RouterOS REST API](https://manual.mikrotik.com/docs/developer-guides/rest-api/)
- [RouterOS Scripting](https://manual.mikrotik.com/docs/developer-guides/scripting/)
- [RouterOS Fetch](https://manual.mikrotik.com/docs/cli-reference/tool/fetch/)
- [Template original Uvatis](https://github.com/Uvatis/mikrotik-captive-portal)

## Status

Fundação de documentação, portal de login, scripts básicos e plano de testes. **Não instalar como solução de cobrança em produção.** A especificação completa das funcionalidades pendentes e os critérios de aceitação estão em docs/REQUIREMENTS-MATRIX.md, docs/ACCEPTANCE-TESTS.md e docs/ARCHITECTURE-DECISION.md. O pagamento automático e a troca de conta pelo painel não são implementáveis com segurança apenas com HTML estático + RouterOS nativo, sem um endpoint de aplicação autenticado.
