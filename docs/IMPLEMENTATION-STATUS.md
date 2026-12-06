# Estado de implementação

## Requisitos definidos

- E50UG / RouterOS 7.20.8 Long-term no diagnóstico anterior.
- Portal, serviço e dados no próprio MikroTik; sem VPS ou banco externo.
- NAND interna para root-dir, estado e certificados; USB exclusivamente para backup.
- R$ 15,00 por 24 horas corridas.
- Até 3 sessões simultâneas.
- Sem limite de banda imposto pelo perfil.
- Trial 10 minutos, reset em 1 dia.
- Cadastro/login por telefone e senha; renovação com mesma identidade.
- Mercado Pago Pix e painel administrativo local.

## Desenvolvido no GitHub

- Portal Hotspot em português com login CHAP e checkout Pix desativado por padrão.
- Serviço Go ARMv5 com imagem scratch, sem shell.
- Criação de Pix, QR Code/copia e cola e consulta server-side.
- Persistência de pedido antes da chamada ao provedor e recuperação por external_reference em caso de resposta perdida.
- Senhas e tokens Mercado Pago cifrados com AES-256-GCM.
- Painel /admin com HTTPS, Basic Auth, allowlist CIDR, rate limit, validação de token e persistência cifrada.
- Credencial por pedido, para continuar consultando cobranças antigas após trocar a conta Mercado Pago.
- Ledger de créditos de 24h e recálculo de validade após reembolso/chargeback detectado.
- Reversão retryable, expiração e desconexão de sessões.
- Limpeza de QR, e-mail e senha transitória após provisionamento.
- Escrita JSON temporária, fsync, rename e rollback em memória quando falha a persistência.
- Preflight somente leitura ampliado.
- Templates RouterOS 07–11 para device-mode, VETH/NAT, CA REST, usuário REST, NTP e fuso.
- Guia de implantação interna NAND e modelo de backup USB.
- Testes unitários de criptografia, CPF, store, REST, CORS, ledger e allowlist.

## CI

O CI executa sintaxe JavaScript, gofmt, testes Go com race detector, go vet, cross-build linux/arm/v5 e construção de arquivo Docker ARMv5. O resultado mais recente precisa ser conferido no GitHub após as últimas alterações. CI não comprova funcionamento no E50UG físico.

## Ainda depende do equipamento e de credenciais reais

- Confirmar pacote Container exato para RouterOS instalado.
- O device-mode anterior era home; habilitar hotspot=yes, container=yes e scheduler=yes e confirmar fisicamente em até 5 minutos.
- Confirmar diretório NAND persistente e espaço depois da extração.
- Definir WAN/LAN, VETH, NAT, firewall e endereços sem conflito.
- Emitir certificado público IP Cloud/ACME e validar exportação automática para o Container.
- Definir IP administrativo separado dos clientes e configurar ADMIN_ALLOWED_CIDRS.
- Testar o USB, backup binário, cópia de state/certs e restauração.
- Homologar pagamentos e chargebacks com credenciais de teste.
- Testar reboot, perda de energia, NTP e falha de rede.

Não existe como concluir esses itens apenas no GitHub. Não instalar em produção nem aceitar pagamentos reais até a homologação.
