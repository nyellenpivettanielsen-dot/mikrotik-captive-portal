# ErnestoNet / MikroTik Captive Portal — checkpoint consolidado (2026-12-12)

## Branch de referência
- Repositório: `nyellenpivettanielsen-dot/mikrotik-captive-portal`
- Branch usada como base: `feature/routeros-native-pix-foundation`
- HEAD anterior ao checkpoint: `1aef13c3a0058db0c10501bddf1146af13c69e48`
- Commit anterior: `fix: align RouterOS Hotspot profile name with 30-day plan`
- A branch `feature/ernestonet-device-registry` continua preservada separadamente; seu checkpoint anterior não deve ser tratado como especificação atual de preços/duração.
- `main` não foi alterada.

## Regras funcionais vigentes
- Plano pago: R$ 15,00 por 30 dias corridos (720 horas); o valor deve ser configurável pelo administrador.
- Alterações no preço do plano devem valer para novas cobranças sem exigir alteração de código/redeploy.
- Acesso pago somente após confirmação server-side do pagamento efetivamente recebido.
- Não confiar em retorno do navegador, print, QR exibido ou callback não autenticado como prova de pagamento.
- Suportar integração com provedores de pagamento por adaptadores; o README atualmente descreve Mercado Pago Pix. InfinitePay tem código/checkpoint histórico na branch de registro de dispositivos e precisa ser confirmado/validado na branch atual antes de ser considerado ativo.
- Portal cativo, autenticação de clientes, renovação e painel administrativo local.
- Até três sessões simultâneas por usuário, conforme configuração atual do projeto.
- Identificação e gestão de dispositivos conectados: associar sessão RouterOS ao cliente/conta, MAC e hostname DHCP quando disponíveis. Não inventar identidade quando o roteador não fornecer dados; exibir dado ausente como não identificado.
- Trial/janela temporária técnica de 10 minutos, separada do plano pago, com reset conforme configuração documentada.
- Não impor limite artificial de banda pelo perfil do projeto.

## O que está registrado no código/documentação da branch base
- Backend local em Go, portal Hotspot e checkout Pix.
- Consulta de status da cobrança pelo backend e provisionamento Hotspot após aprovação.
- Ledger/créditos de 30 dias; reconciliação periódica de pagamento e tratamento de estorno/chargeback descritos no README.
- Painel administrativo local para configurar credencial do Mercado Pago; token cifrado com AES-256-GCM e credencial histórica da cobrança preservada para reconciliação, conforme README.
- Scripts RouterOS para preflight, perfil Hotspot de 30 dias, trial, walled garden, Container, certificados, usuário REST e sincronização de horário.
- Perfil RouterOS e templates de Container foram alinhados de `plano-24h` para `plano-30d` no commit HEAD anterior.
- README informa que checkout fica desativado por padrão até concluir certificados e validações de rede.

## Segurança e integridade
- Nunca armazenar no GitHub tokens reais, senhas, chaves privadas, CPF ou dados pessoais de clientes.
- Valores de exemplo devem ser claramente identificados como exemplos; nenhuma transação ou dispositivo fictício deve ser apresentada como real.
- Webhooks precisam de validação de autenticidade; confirmação final deve ser consultada no provedor pelo backend.
- Cada pagamento deve ser idempotente para impedir liberação duplicada.
- Não liberar acesso por valor divergente, cobrança pendente, expirada, cancelada ou não localizada.
- Registrar identificador da cobrança, provedor, valor, estado, cliente associado e datas relevantes sem expor segredo.
- Administração protegida por autenticação, TLS e restrição de rede conforme documentação.

## Estado de implantação
- CI/compilação em ARMv5 e testes foram documentados no checkpoint anterior da branch `feature/ernestonet-device-registry`; isso não prova que a HEAD desta branch foi integralmente testada neste checkpoint.
- Não há confirmação de instalação/homologação em um E50UG físico.
- NAND interna para runtime/dados é uma decisão específica do projeto e contraria a recomendação geral da MikroTik de usar armazenamento externo para volumes Container. Só avançar após medir espaço real e margem de segurança; USB é reservado para backup.
- Não aplicar scripts de firewall, device-mode ou Hotspot sem revisar a topologia real e possuir backup criptografado testado.
- Checkout não deve ser anunciado como produção antes de certificados públicos, conectividade, webhook/retorno, reconciliação e testes físicos estarem validados.

## Pendências para considerar integração de pagamento pronta
1. Configurar credenciais reais do provedor no painel/ambiente seguro (nunca no repositório).
2. Configurar certificado TLS público e validar domínio/IP, relógio, DNS, CORS e conectividade.
3. Configurar e validar webhook e também consulta server-side de confirmação.
4. Testar pagamento aprovado, pendente, expirado, cancelado, valor incorreto, duplicidade, reembolso e chargeback.
5. Confirmar que preço editado pelo administrador é aplicado dinamicamente a novas cobranças e não altera retroativamente cobranças existentes.
6. Confirmar associação inequívoca pagamento → cliente → usuário Hotspot e concessão de 30 dias a partir da regra temporal implementada.
7. Validar expiração, renovação e sessões/dispositivos no RouterOS.
8. Revisar e executar testes de aceitação no equipamento real; não usar dados fictícios para simular produção.

## Próximo passo operacional seguro
1. Fazer backup criptografado do MikroTik e confirmar a cópia no USB.
2. Executar somente o preflight de leitura.
3. Conferir modelo, RouterOS, pacotes, device-mode, discos/NAND, WAN/LAN, bridge, DHCP, VLAN/PPPoE, DNS, rotas e firewall.
4. Revisar os resultados antes de qualquer comando de instalação ou alteração.
5. Depois concluir certificados/rede e homologar o fluxo de pagamento de ponta a ponta.

## Nota sobre histórico
O checkpoint da branch `feature/ernestonet-device-registry` registrava preço/duração de R$ 15,00 por 24 horas. Esse ponto está obsoleto para a regra atual e foi deliberadamente corrigido aqui para R$ 15,00 por 30 dias. A branch histórica permanece intacta.
