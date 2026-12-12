# ErnestoNet — Hotspot PIX para MikroTik hEX (E50UG)

Projeto de portal cativo e pagamento Pix Mercado Pago para o MikroTik E50UG (hEX Refresh). O objetivo é manter portal, serviço, cadastro, estado e controle de acesso no próprio MikroTik. O USB fica reservado exclusivamente para backup.

## Requisitos do projeto

- E50UG / RouterOS v7.
- Serviço local no Container ARMv5 do próprio roteador; sem VPS, banco ou backend externo.
- Root-dir, estado e certificados na NAND interna, sujeito à medição de espaço e ao risco de desgaste.
- USB exclusivamente para backup.
- Plano R$ 15,00 por 24 horas corridas.
- Até 3 dispositivos cadastrados permanentemente por conta, identificados por MAC, e até 3 sessões simultâneas.
- Sem limitação artificial de velocidade ou franquia de dados.
- Sem limite de banda imposto pelo perfil do projeto.
- Degustação gratuita de 10 minutos por MAC, controlada pelo Hotspot RouterOS; após o prazo, exige plano pago para continuar navegando.
- Cadastro/login por telefone e senha; renovação com a mesma identidade.
- Mercado Pago Pix com confirmação consultada pelo backend.
- Painel administrativo local com visão de clientes, sessões, cobranças, bloqueio/liberação e configuração do Access Token Mercado Pago, restrito por senha e IP.
- Cadastro independente da compra e painel do cliente com validade, tempo restante e aparelhos cadastrados.

## Dispositivos do cliente

Após um login pago bem-sucedido, o serviço consulta a sessão ativa no RouterOS e vincula o MAC observado à conta. O limite é de três MACs persistentes, e não apenas três sessões abertas. O hostname da concessão DHCP é usado como nome quando disponível; caso contrário, o portal atribui um nome genérico que o cliente pode alterar. O cliente também pode remover um aparelho antigo para liberar uma vaga. Celulares que usam MAC privado/aleatório podem apresentar outro identificador e precisar de novo cadastro.

## Estado técnico

O serviço Go cria cobrança Pix, consulta status diretamente no Mercado Pago, provisiona usuário Hotspot após aprovação e mantém ledger de créditos de 24 horas. Reembolso/chargeback detectado na consulta periódica remove o crédito revertido e recalcula o prazo restante.

O painel `/admin` valida a nova credencial no Mercado Pago, cifra o token com AES-256-GCM e grava no armazenamento local. Cada cobrança mantém sua credencial cifrada para permitir a reconciliação de pagamentos antigos depois de uma troca de conta.

O checkout continua desativado por padrão até emitir o certificado IP Cloud/ACME, exportá-lo para o Container e validar VETH, firewall, CORS e rede real. O cadastro de conta não libera internet: somente pagamento aprovado ou liberação manual pelo administrador ativa o usuário Hotspot.

## Limite físico importante

O E50UG usa CPU EN7562CT e somente aceita imagens Container arm32v5. A MikroTik recomenda armazenamento externo para volumes Container e desaconselha a NAND interna. O requisito deste projeto é usar a NAND para runtime e dados, USB só para backup; portanto a instalação é uma exceção à recomendação oficial e só pode avançar após medir o pacote, a extração e a margem livre. Se não houver espaço seguro, parar.

## Estrutura

- `local-service/`: backend Go, painel administrativo embutido e imagem ARMv5.
- `hotspot/`: portal de cadastro/login, painel do cliente, status da conexão, página de degustação e checkout Pix.
- `routeros/21-trial-10min-template.rsc`: configuração da degustação de 10 minutos por MAC (ajustar o Server Profile real antes de executar).
- `routeros/`: scripts de diagnóstico, perfis e backup USB.
- `docs/INTERNAL-NAND-DEPLOYMENT.md`: arquitetura com NAND local e USB apenas para backup.
- `docs/LOCAL-CONTAINER-FEASIBILITY.md`: restrições físicas e de Container.
- `docs/LOCAL-SERVICE-SECURITY.md`: segredos, REST, TLS e painel.
- `docs/ACCEPTANCE-TESTS.md`: testes de homologação.

## Antes de executar

1. Não resetar o MikroTik.
2. Criar backup binário criptografado e testar cópia no USB.
3. Executar somente `routeros/00-preflight.rsc`.
4. Conferir portas, bridge, DHCP, rotas, DNS, disco, device-mode e arquivos existentes.
5. Instalar primeiro container-7.20.8-arm.npk; depois habilitar hotspot=yes, container=yes e scheduler=yes em device-mode, seguindo o prompt de confirmação física. Não segurar RESET.
6. Não alterar firewall até revisar a saída real.

Nunca comite tokens, senhas, CPF, dados de clientes ou exports sensíveis. CI bem-sucedido não equivale a teste no E50UG físico.

## Scripts de implantação

- routeros/07-enable-required-device-mode.rsc: ativa Hotspot e Container com confirmação física.
- routeros/08-container-network-template.rsc: VETH isolada, NAT e encaminhamento da API local.
- routeros/09-rest-certificate-template.rsc: CA interna para REST RouterOS.
- routeros/10-rest-user-template.rsc: usuário REST dedicado, HTTPS-only e serviços legados desligados.
- routeros/11-time-sync-template.rsc: NTP e fuso de São Paulo.
- routeros/12-public-acme-certificate-template.rsc: certificado público pelo IP Cloud/ACME.
- routeros/13-hotspot-https-profile-template.rsc: ativa HTTPS no Hotspot.
- routeros/14-export-api-cert-template.rsc: exporta certificado renovado para o Container.
- routeros/15-schedule-cert-refresh-template.rsc: atualização diária do certificado da API.

## Links

- [Guia de preparação](docs/PRE-INSTALL-READINESS.md)
- [Implantação interna na NAND](docs/INTERNAL-NAND-DEPLOYMENT.md)
- [Painel administrativo](docs/ADMIN-PANEL-PLAN.md)
- [Backup USB manual](routeros/06-usb-backup-template.rsc)
- [MikroTik Container docs](https://manual.mikrotik.com/docs/containers/)
- [E50UG / hEX Refresh](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)

Branch de desenvolvimento e PR draft permanecem abertos. Nada foi instalado no equipamento físico.
