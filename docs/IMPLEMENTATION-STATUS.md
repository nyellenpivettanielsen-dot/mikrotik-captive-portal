# Estado de implementação

## Requisitos confirmados
- MikroTik E50UG / RouterOS v7.
- Serviço local experimental em container, sem VPS e sem assumir uso de USB.
- NAND interna de 128 MB; a viabilidade precisa ser comprovada antes de ativar containers.
- R$ 15,00 por 24 horas corridas.
- Até 3 sessões simultâneas por usuário.
- Sem limite de banda imposto pelo perfil do projeto.
- Trial pretendido de 10 minutos, reset em 1 dia.
- Cadastro e login por telefone e senha.
- Renovação com a mesma identidade.
- Painel administrativo para trocar conta Mercado Pago.
- GitHub para desenvolvimento; runtime independente do GitHub.

## Implementado no repositório (não significa validado no roteador)
- Portal em português, login CHAP e Trial condicional.
- Painel Pix experimental com telefone, e-mail, senha, QR Code, copia e cola e consulta de status; botão desativado até configurar endpoint.
- API Go em `local-service/`, compilável para linux/arm/v5.
- Criação Pix Mercado Pago e consulta server-side.
- Senha cifrada em repouso com AES-256-GCM.
- Cliente REST RouterOS com HTTPS e validação de certificado.
- Provisionamento após aprovação, renovação de 24h, vencimento absoluto e desconexão/desativação.
- Bloqueio de cadastro de telefone já existente no RouterOS sem registro local.
- CI: sintaxe JS, testes Go, vet, cross-build ARMv5 e construção OCI sem publicação.
- Documentação de segurança, viabilidade NAND, critérios de aceitação e preparação pré-instalação.\n- Preflight somente leitura ampliado para portas, bridge ports, interface lists, DHCP client, rotas e DNS.\n- Polling do checkout limitado para não ficar consultando indefinidamente.\n- Store: rollback em memória quando uma gravação JSON falha.

## Pendente / não validado
- Testes físicos no E50UG: pacote container, espaço NAND, RAM, imagem arm32v5 e desempenho.
- Rede VETH, firewall, NAT e certificado TLS do RouterOS.
- Credenciais de teste Mercado Pago e homologação ponta a ponta.
- Painel administrativo seguro para trocar Access Token/conta MP (especificação em `docs/ADMIN-PANEL-PLAN.md`; implementação pendente).
- Tratamento de estorno, chargeback, pagamentos duplicados e suporte operacional.
- Retenção/limpeza de dados, backup e restauração transacional.
- Teste de reboot, NTP, perda de energia e recuperação de pedidos.
- Integração definitiva da URL da API no portal (continua vazia por segurança).

## Próximo passo obrigatório
Executar `routeros/00-preflight.rsc` no equipamento e enviar a saída redigida. Consultar também `docs/PRE-INSTALL-READINESS.md` antes de qualquer instalação. Não habilitar Container nem mudar device-mode até confirmar versão, pacote, espaço NAND e plano de recuperação.
