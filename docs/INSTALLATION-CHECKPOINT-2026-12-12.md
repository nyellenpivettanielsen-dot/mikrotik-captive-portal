# ErnestoNet — checkpoint de desenvolvimento (2026-12-12)

## Estado do GitHub
- Repositório: `nyellenpivettanielsen-dot/mikrotik-captive-portal`
- Branch de desenvolvimento: `feature/ernestonet-device-registry`
- Branch base: `feature/routeros-native-pix-foundation`
- Pull request: #2 (draft, aberto; não mesclado)
- HEAD conferido antes deste checkpoint: `699a887b2ad69418747b2e4f1552af15b1e10ed2`
- CI do commit de código `46957846e0c61fad4ec05584d098954567214465`: concluído com sucesso (testes Go, go vet, cross-build ARMv5 e imagem Container ARMv5). O HEAD atual inclui atualização posterior somente de documentação.

## Escopo já versionado
- Portal de cadastro/login, painel do cliente, renovação e checkout.
- Registro de até três MACs por conta, identificação por sessão RouterOS e hostname DHCP quando disponível.
- Janela temporária de até 10 minutos para concluir pagamento; não é degustação nem plano gratuito.
- Mercado Pago Pix e InfinitePay Checkout Integrado, com confirmação server-side antes de liberar acesso.
- Painel administrativo local, clientes, sessões, pagamentos, bloqueio/liberação e configuração de gateway.
- Templates RouterOS, rede do Container, webhook isolado e documentação de segurança, implantação, requisitos e testes de aceitação.

## Regras funcionais registradas
- Plano de referência: R$ 15,00 por 24 horas corridas.
- Até três dispositivos persistentes por conta e até três sessões simultâneas.
- Sem franquia de dados ou limite artificial de velocidade imposto pelo projeto.
- Nenhum acesso pago antes da confirmação do pagamento pelo backend.
- A janela temporária começa quando o cliente aciona o acesso temporário; não começa apenas ao associar ao Wi-Fi.
- A credencial administrativa e as credenciais de pagamento não devem ser gravadas neste repositório.

## Pendências antes da instalação física
1. Fazer backup criptografado do MikroTik e confirmar a cópia no USB.
2. Executar apenas o preflight de leitura e conferir modelo, RouterOS, pacotes, device-mode, NAND e discos.
3. Mapear WAN/LAN, bridge, DHCP, PPPoE/VLAN, DNS, rotas e firewall reais antes de aplicar templates.
4. Confirmar se o device-mode permite Container/Hotspot e se a versão do pacote Container é compatível.
5. Medir o espaço disponível na NAND antes e depois da extração; parar se não houver margem segura. A preferência do projeto é runtime/estado/certificados na NAND e USB somente para backup, embora a MikroTik recomende armazenamento externo para containers.
6. Configurar TLS/certificados, VETH, usuário REST dedicado e firewall restrito.
7. Validar a acessibilidade pública da porta TCP/8444 para webhook InfinitePay; sob CGNAT, usar o retorno do comprador ao portal para confirmação server-side.
8. Homologar Hotspot, limite de três MACs/sessões, janela de 10 minutos, identificação DHCP, pagamentos, renovação, expiração, bloqueio, reboot, backup e restauração.
9. Não aceitar pagamentos reais de clientes nem declarar produção antes de concluir os testes físicos.

## Próxima ação acordada
Iniciar pela coleta de diagnóstico somente leitura no WinBox/Terminal:
- `/system/resource/print`
- `/system/package/print`
- `/system/device-mode/print`
- `/disk/print`

Não executar comandos de instalação, alteração de firewall, device-mode ou Hotspot antes de revisar os resultados e confirmar a topologia do roteador.

## Limitação conhecida
CI aprovado e artefato ARMv5 gerado não significam que o software foi instalado ou homologado em um E50UG físico. A validação real no equipamento continua pendente.
