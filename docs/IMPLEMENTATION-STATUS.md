# Estado de implementação — ErnestoNet

## Requisitos definidos

- MikroTik E50UG / RouterOS 7.20.8 Long-term conforme diagnóstico anterior.
- Portal, backend, cadastro, estado e certificados no próprio MikroTik; sem VPS ou banco de aplicação externo.
- NAND interna para Container/root-dir e mounts; USB exclusivamente para backup.
- R$ 15,00 por 24 horas corridas, configurável por `PRICE_CENTS`.
- Até 3 dispositivos persistentes por conta e até 3 sessões simultâneas.
- Sem limite artificial de banda ou franquia de dados imposto pelo projeto.
- Cadastro com nome completo, telefone, e-mail e senha.
- Janela de acesso temporário de 10 minutos por MAC para que o cliente acesse o portal e consiga concluir o pagamento. Não é degustação nem plano gratuito.
- Acesso pago só é provisionado após confirmação server-side pelo gateway.
- Mercado Pago e InfinitePay como provedores implementados; cada gateway adicional exige adaptador próprio.

## Desenvolvido no branch

- Portal em português com cadastro, login, painel do cliente, renovação, QR Pix e checkout hospedado.
- Cadastro guarda nome real informado pelo cliente, telefone e e-mail; conta sem plano não recebe acesso Hotspot.
- Backend Go para linux/arm/v5 e imagem Docker scratch.
- Mercado Pago: criação Pix, recuperação por referência, consulta server-side, validação de ID, referência, BRL e valor.
- InfinitePay: criação de link Checkout com pedido único e validade, retorno para o portal, webhook em listener HTTPS isolado na porta 8444 e confirmação via `payment_check` no servidor.
- Credenciais Mercado Pago e InfinitePay cifradas em AES-256-GCM no state.json; pedidos guardam a credencial usada para reconciliação.
- Provedor ativo selecionável no painel administrativo; o painel permite inserir Access Token Mercado Pago ou InfiniteTag/API Key InfinitePay.
- Pagamento pendente, não identificado, com valor divergente ou não confirmado nunca libera acesso.
- Eventos `refunded` InfinitePay são sinalizados para revisão: o webhook não tem assinatura e o Checkout API não oferece consulta de estorno documentada que diferencie com segurança estorno de pagamento pendente. Eventos `canceled`/`payment_failed` não liberam acesso. Não há reversão automática com base somente no aviso.
- Painel administrativo mostra nome/telefone/e-mail do cliente, gateway e estado do pagamento; sessões atuais com dispositivo, MAC, IP, tempo, conta responsável e hostname DHCP quando fornecido.
- Nome de dispositivo é o escolhido pelo cliente ou o hostname real fornecido pelo DHCP. Se não houver, a interface informa “Não identificado pelo roteador”; não inventa fabricante ou modelo.
- Até três MACs persistentes por conta; backend valida usuário + IP + MAC na sessão ativa RouterOS e desconecta o quarto MAC.
- Janela de pagamento RouterOS de 10 minutos por MAC, apresentada no portal como acesso temporário para concluir pagamento.
- Ledger de créditos de 24h, renovação, expiração automática, bloqueio/liberação administrativa e reconciliação do Mercado Pago.
- Backup binário criptografado e cópia de rootfs/data/certs/portal para USB; procedimento de restauração documentado.
- CI valida JavaScript, gofmt, testes Go com race detector, go vet, cross-build ARMv5 e construção de TAR Docker.

## Ainda depende do aparelho, rede e credenciais reais

- Instalar pacote Container compatível, confirmar device-mode e espaço seguro na NAND.
- Confirmar WAN/LAN, DHCP/PPPoE/VLAN, bridge, NAT e firewall reais.
- Emitir certificado público IP Cloud/ACME e confirmar renovação.
- Configurar IP administrativo e ADMIN_ALLOWED_CIDRS.
- Aplicar o encaminhamento WAN TCP/8444 para o listener de webhook InfinitePay; se houver CGNAT, webhook de entrada não funcionará e a confirmação dependerá do retorno do comprador ao portal.
- Inserir credenciais reais do gateway no painel. InfinitePay Checkout não oferece sandbox; seu primeiro teste requer transação real de baixo valor. A documentação do provedor também informa que o cartão permanece disponível no Checkout, mesmo quando o Pix é habilitado.
- Testar pagamento, renovação, estorno, vencimento, três aparelhos, MAC privado, DHCP hostname, Android/iOS/Windows, reboot, falha de energia e restauração USB.
- Confirmar no Hotspot real que /ip/hotspot/active retorna MAC/endereço e que o IP visto pelo Container corresponde ao IP do cliente.
- Confirmar DNS/certificado/CORS da API local e que appRoot/portal/alogin.html é selecionado pelo perfil Hotspot.

## Limite e critério de produção

CI aprovado significa que código, testes automatizados e imagem foram construídos; não significa que o E50UG físico está homologado. A instalação na NAND contraria a recomendação MikroTik de usar armazenamento externo e só deve avançar com margem segura. Não aceitar pagamentos reais nem marcar o PR como produção antes de todos os testes físicos e de aceitação.
