# Viabilidade — E50UG / RouterOS v7 / NAND interna

## Decisão
O projeto prioriza RouterOS nativo, arquivos do Hotspot na NAND, sem USB, container, VPS ou banco externo. O GitHub é apenas desenvolvimento e distribuição; o roteador deve continuar funcionando sem GitHub.

## O que é nativamente viável
- Servir HTML/CSS/JS pelo Hotspot.
- Criar perfis e usuários Hotspot.
- Limitar sessões simultâneas com `shared-users=3`.
- Conceder Trial com `trial-uptime-limit=10m` e `trial-uptime-reset=1d`.
- Executar tarefas agendadas e scripts RouterOS.
- Fazer chamadas HTTPS de saída com `/tool fetch`.

## Opção A: serviço local em Container ARMv5\nFoi escolhido um protótipo de aplicação Go local, executado em Container RouterOS. Ele mantém credenciais no servidor, cria Pix no Mercado Pago, consulta status e provisiona o Hotspot por REST TLS. O código está em `local-service/` e sua compatibilidade depende da validação do E50UG e do espaço NAND. Consulte `docs/LOCAL-CONTAINER-FEASIBILITY.md`.\n\nO serviço não elimina o risco do armazenamento: a MikroTik recomenda disco externo e desaconselha volumes na NAND interna. Como o projeto não assume USB, não instalar até medir espaço e tamanho da imagem.\n\n## Limite crítico: Pix automático sem backend
O RouterOS não é um servidor de aplicação HTTP genérico para receber formulários do navegador e responder com dados dinâmicos. A REST API RouterOS não deve ser chamada diretamente pelo portal: ela usa autenticação Basic e a documentação informa que não fornece CORS/preflight (OPTIONS retorna 503). Credenciais colocadas no JavaScript seriam extraídas por qualquer cliente.

A criação de pagamentos Pix e consulta de status pela API Mercado Pago requerem Access Token privado. Não colocar token no HTML/JS, no repositório, em comentários, no histórico de comandos ou em arquivos exportados. O RouterOS pode fazer requisições HTTPS de saída, mas isso, sozinho, não cria um endpoint seguro entre o navegador e os scripts locais.

Portanto, o fluxo de pagamentos depende do container local, não apenas do HTML/JS público. O protótipo foi criado, mas ainda precisa de validação física, segurança e homologação. Não usar pagamentos reais antes de concluir os testes.

## Tempo de acesso: 24 horas corridas
`session-timeout=1d` limita cada sessão, mas um usuário pode autenticar novamente. `limit-uptime=1d` soma tempo conectado e não significa 24 horas corridas desde o pagamento. O requisito comercial necessita um vencimento absoluto persistido (timestamp) e uma rotina que remova/desabilite o usuário e desconecte sessões ao vencer. RouterOS script pode ser parte dessa rotina, mas a lógica persistente, relógio/NTP, reinicialização e atomicidade precisam ser testados antes de produção.

## Trial
Trial é por dispositivo/MAC e o RouterOS cria usuário dinâmico `T-` para cada MAC. O limite de 10 minutos e reset de 1 dia podem ser configurados no perfil Hotspot, mas a regra de negócio “trial começa quando o Pix é solicitado” não é idêntica ao trial padrão: o link de Trial é uma ação independente. Testar com MAC randomization e múltiplos dispositivos.

## Limite de dispositivos
`shared-users=3` limita três sessões simultâneas com o mesmo usuário. Não significa necessariamente três dispositivos permanentemente vinculados à conta. Hostname/DHCP lease e MAC devem ser cruzados com Hotspot Active/Host para administração.

## NAND e persistência
128 MB é capacidade nominal; verificar `free-hdd-space` e não gravar logs continuamente na flash. Guardar apenas arquivos pequenos, fazer backup e evitar writes frequentes. Não instalar containers na NAND.

## Segurança mínima
- Trocar senhas que tenham sido partilhadas em chats.
- Não expor REST, Winbox, SSH ou WebFig à rede Hotspot.
- REST somente HTTPS, certificado válido, origem administrativa restrita e usuário de privilégio mínimo.
- Walled Garden deve liberar somente os hosts efetivamente necessários; domínio amplo pode abrir acesso não desejado.
- Token MP somente em armazenamento protegido e nunca em GitHub ou portal.
- Testar em ambiente isolado e fazer backup antes de qualquer alteração.

## Fontes técnicas
- [HotSpot RouterOS](https://manual.mikrotik.com/docs/authentication-authorization-accounting/hotspot-captive-portal/)
- [REST API RouterOS](https://manual.mikrotik.com/docs/developer-guides/rest-api/)
- [Fetch RouterOS](https://manual.mikrotik.com/docs/cli-reference/tool/fetch/)
- [Scripting RouterOS](https://manual.mikrotik.com/docs/developer-guides/scripting/)
