# MikroTik Hotspot Pix — E50UG / RouterOS v7

Projeto de portal cativo com pagamento Pix Mercado Pago e serviço local experimental para o MikroTik E50UG (hEX Refresh).

## Requisitos definidos

- E50UG / RouterOS v7.
- Portal na NAND interna; sem VPS e sem banco externo.
- Serviço de aplicação local em Container ARMv5 em avaliação; o projeto não assume uso de USB.
- Plano de R$ 15,00 por 24 horas corridas.
- Até 3 sessões simultâneas por usuário.
- Sem limite de banda imposto pelo perfil do projeto.
- Trial de 10 minutos, reset em 1 dia.
- Cadastro/login por telefone e senha.
- Renovação com a mesma identidade.
- Mercado Pago Pix; painel administrativo para trocar conta ainda pendente.

## Estado técnico

O repositório contém um protótipo Go que cria cobrança Pix, consulta a aprovação no Mercado Pago e, após aprovação validada pelo servidor, provisiona o usuário Hotspot por REST HTTPS. Também cifra a senha em repouso e mantém vencimento absoluto de 24 horas, com rotina de desativação e desconexão.

O portal possui uma área Pix com formulário, QR Code, copia e cola e polling. **Ela permanece desativada por padrão** até configurar e validar HTTPS confiável no Hotspot e na API local, rede VETH, firewall, CORS e certificados.

**Não instalar em produção nem usar Access Token real.** O protótipo não foi homologado no E50UG físico. Painel administrativo para trocar conta Mercado Pago, tratamento de estorno/chargeback, retenção e backup transacional ainda estão pendentes.

## Limite de hardware

O E50UG usa CPU EN7562CT, 512 MB RAM e 128 MB NAND. A documentação MikroTik restringe esse processador a imagens arm32v5 no Container e recomenda armazenamento externo, desaconselhando volumes na NAND interna. Como o projeto não assume USB, não habilitar Container nem alterar device-mode antes de:
1. executar o preflight somente leitura;
2. medir espaço NAND livre e confirmar o pacote container;
3. medir tamanho da imagem ARMv5 e validar plano de recuperação.

## Estrutura

- `local-service/`: serviço Go Pix/Hotspot e Dockerfile ARMv5.
- `hotspot/`: portal, login CHAP e checkout Pix desativado por padrão.
- `routeros/`: scripts de diagnóstico e configuração Hotspot.
- `docs/LOCAL-CONTAINER-FEASIBILITY.md`: compatibilidade ARMv5/NAND.
- `docs/LOCAL-SERVICE-SECURITY.md`: segredos, REST e rede.
- `docs/ACCEPTANCE-TESTS.md`: plano de homologação.
- `docs/REQUIREMENTS-MATRIX.md`: requisitos e estado real.
- `docs/PRE-INSTALL-READINESS.md`: topologia e bloqueios pré-instalação.\n- `docs/INTERNAL-NAND-DEPLOYMENT.md`: desenho exigido com serviço e dados na NAND e USB somente para backup.\n- `docs/ADMIN-PANEL-PLAN.md`: segurança do painel administrativo.\n- `routeros/06-usb-backup-template.rsc`: backup manual criptografado para USB.
- `docs/ADMIN-PANEL-PLAN.md`: requisitos para o futuro painel administrativo Mercado Pago.

## Antes de executar

1. Faça backup do roteador.
2. Execute somente `routeros/00-preflight.rsc`.
3. Envie a saída redigida para revisão.
4. Não habilite Container, REST ou regras de firewall antes da análise do estado real.
5. Nunca comite tokens, senhas, dados pessoais ou exports completos.

## Segurança

- Access Token Mercado Pago e senha REST ficam somente no ambiente protegido do container.
- A REST API deve usar HTTPS com certificado confiável, usuário dedicado e restrição por IP/firewall.
- Não expor REST, Winbox, SSH ou porta do serviço na WAN/rede de clientes.
- A chave AES e o banco local precisam de backup seguro conjunto.
- Não aceitar pagamentos reais até a homologação completa.

## Referências

- [MikroTik hEX Refresh / E50UG](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)
- [RouterOS Containers](https://manual.mikrotik.com/docs/containers/)
- [RouterOS REST API](https://manual.mikrotik.com/docs/developer-guides/rest-api/)
- [Mercado Pago Pix](https://www.mercadopago.com.br/developers/pt/docs/checkout-api-payments/integration-configuration/integrate-pix)
- [Template original Uvatis](https://github.com/Uvatis/mikrotik-captive-portal)

## Status

Branch de desenvolvimento e PR draft abertos. CI valida sintaxe, testes Go, análise estática e cross-build ARMv5. O equipamento ainda não foi alterado.
