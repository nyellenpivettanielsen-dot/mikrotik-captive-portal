# Plano de testes de aceitação

Executar em laboratório, com backup e rede isolada. Não aceitar pagamentos reais de clientes antes de aprovar os testes de plataforma e segurança. A InfinitePay Checkout não oferece sandbox; seu teste de integração requer uma transação real de baixo valor, somente depois que o ambiente estiver protegido e autorizado.

## A. Plataforma e recuperação
- [ ] Confirmar modelo E50UG, RouterOS v7.20.8 e arquitetura arm32v5.
- [ ] Confirmar pacote Container compatível com versão e plataforma.
- [ ] Registrar espaço NAND livre antes/depois; confirmar imagem e rootfs sem comprometer RouterOS.
- [ ] Confirmar portal e backend sem dependência do GitHub em runtime.
- [ ] Confirmar IP Cloud DDNS, certificado ACME válido e renovação automática.
- [ ] Confirmar Hotspot HTTPS, API local 8443 e listener webhook isolado 8444.
- [ ] Confirmar anúncio captive-portal via DHCP e https-redirect=no.
- [ ] Confirmar login CHAP sem POST de credenciais em HTTP.
- [ ] Confirmar persistência do root-dir após reboot e backup/restauração do JSON junto da chave AES.
- [ ] Confirmar NTP, relógio e fuso de São Paulo.

## B. Portal, cadastro e autenticação
- [ ] Criar conta com nome completo, telefone, e-mail e senha; confirmar que cadastro não libera internet.
- [ ] Confirmar duplicidade de telefone recusada.
- [ ] Testar login e painel com nome, plano, vencimento, tempo restante e aparelhos.
- [ ] Testar senha incorreta e rate limit.
- [ ] Confirmar que o checkout fica desabilitado sem gateway configurado.
- [ ] Confirmar CPF obrigatório apenas no Mercado Pago; não exigido pelo Checkout InfinitePay.
- [ ] Confirmar que arquivos JS/CSS são locais e que o portal abre nos navegadores Android, iOS e Windows.

## C. Janela temporária para pagamento
- [ ] Confirmar que o botão usa o texto “Acessar por 10 minutos para concluir o pagamento”.
- [ ] Confirmar que a janela de 10 minutos inicia pelo link do RouterOS, por MAC, e não é chamada de degustação no portal.
- [ ] Confirmar que a janela não cria conta paga, crédito de 24h ou estado de pagamento aprovado.
- [ ] Confirmar que o usuário temporário aparece no painel como “Acesso temporário para pagamento”, sem inventar proprietário.
- [ ] Confirmar encerramento da navegação geral aos 10 minutos e retorno ao portal.\n- [ ] Confirmar que, após o prazo, somente o portal/API local e o checkout hospedado InfinitePay permanecem acessíveis pelo Walled Garden; outros sites continuam bloqueados.
- [ ] Confirmar que cadastro sem pagamento e pagamento pendente/recusado não liberam usuário Hotspot pago.

## D. Identificação de dispositivos
- [ ] Conectar um dispositivo e conferir MAC/IP diretamente em /ip/hotspot/active.
- [ ] Confirmar nome de host DHCP quando fornecido.
- [ ] Confirmar que, sem hostname, o painel mostra “Não identificado pelo roteador”, nunca fabricante/modelo inventado.
- [ ] Confirmar que o painel relaciona sessão ao nome, telefone e e-mail da conta autenticada.
- [ ] Renomear aparelho no painel do cliente e confirmar persistência.
- [ ] Conectar 1, 2 e 3 MACs; confirmar que o quarto MAC é desconectado.
- [ ] Remover um aparelho e confirmar que a vaga é liberada.
- [ ] Testar MAC privado/aleatório em Android/iOS e documentar o comportamento.

## E. Pagamentos e provisionamento

### Mercado Pago
- [ ] Usar credenciais de teste e validar o Access Token no painel.
- [ ] Confirmar criação de Pix de R$ 15,00, QR/copia e cola e expiração.
- [ ] Confirmar que CPF é validado no servidor e não persistido.
- [ ] Confirmar que o browser não consegue declarar pagamento aprovado.
- [ ] Confirmar consulta server-side, payment ID, external_reference, BRL e valor original.
- [ ] Simular pagamento pendente, aprovado, recusado, expirado, falha HTTP e resposta perdida na criação.
- [ ] Confirmar recuperação de cobrança e que o prazo de 24h não é somado duas vezes.

### InfinitePay
- [ ] Configurar InfiniteTag e API Key `inchk_` pelo painel; confirmar cifragem no state.json e ausência da chave no browser/logs.
- [ ] Confirmar geração do link de checkout com order_nsu local, valor fixado no backend, pagamento único e validade.
- [ ] Confirmar que a URL de webhook usa HTTPS e porta 8444; o listener expõe somente a rota de webhook.
- [ ] Confirmar encaminhamento WAN TCP/8444 e que o painel/admin não fica exposto nessa porta.
- [ ] Confirmar que webhook unsigned nunca libera por si só: cada notificação deve ser confirmada por `payment_check`.
- [ ] Confirmar order_nsu, transaction_nsu, slug, success, paid e amount original.
- [ ] Confirmar que paid_amount maior por taxas não é confundido com valor original.
- [ ] Confirmar retorno do checkout ao portal e confirmação server-side mesmo quando o webhook não chega.
- [ ] Executar uma transação real de baixo valor somente após autorizar o teste; a InfinitePay não oferece sandbox para este Checkout.
- [ ] Confirmar que CGNAT impede webhook de entrada e que o fluxo de retorno do comprador funciona como alternativa.
- [ ] Confirmar que aviso de estorno/cancelamento só cria alerta de revisão; não deve liberar nem bloquear automaticamente sem verificação confiável.
- [ ] Documentar que cartão permanece habilitado no Checkout InfinitePay; o provedor não permite desligá-lo totalmente.

### Liberação no MikroTik
- [ ] Confirmar que apenas confirmação server-side aprovada e valor correto cria/renova usuário Hotspot.
- [ ] Confirmar perfil plano-24h e shared-users=3.
- [ ] Simular RouterOS REST indisponível após aprovação e confirmar retry seguro.
- [ ] Confirmar que usuário vencido é desativado e desconectado pelo worker.
- [ ] Confirmar que trocar o provedor ativo não altera a credencial histórica de pedidos existentes.

## F. Validade e renovação
- [ ] Confirmar 24h desde a aprovação real.
- [ ] Renovar antes do vencimento: somar 24h ao vencimento atual.
- [ ] Renovar depois do vencimento: iniciar 24h na nova aprovação.
- [ ] Reiniciar Container/roteador e confirmar que o vencimento não é perdido.
- [ ] Testar NTP indisponível, relógio incorreto e duas tentativas simultâneas para o mesmo telefone.

## G. Painéis e administração
- [ ] Confirmar lista de clientes com nome real cadastrado, telefone, e-mail, status, vencimento e aparelhos.
- [ ] Confirmar lista de conectados com dispositivo/hostname real, MAC, IP, tempo, conta responsável e e-mail.
- [ ] Confirmar “Não identificado pelo roteador” quando o hostname não existir.
- [ ] Confirmar pagamentos com nome, telefone, provedor, valor, status, data, aprovação e provisionamento.
- [ ] Testar bloqueio, desconexão e liberação administrativa.
- [ ] Confirmar configuração e troca de Mercado Pago/InfinitePay pelo painel.

## H. Segurança e operação
- [ ] Confirmar HTTPS confiável em 443, 8443 e 8444.
- [ ] Confirmar CORS restrito à origem do portal.
- [ ] Confirmar admin Basic Auth, allowlist CIDR, 404 fora da allowlist e 401 para senha errada.
- [ ] Confirmar que WAN:8444 só alcança o handler webhook; WAN não alcança /admin nem as APIs de clientes.
- [ ] Confirmar que REST/Winbox/SSH não são acessíveis pela rede de clientes nem pela WAN.
- [ ] Confirmar que tokens, API Keys, senha REST, senha Hotspot e DATA_ENCRYPTION_KEY não aparecem em logs, HTML, JS ou Git.
- [ ] Testar backup USB e restauração integral.
- [ ] Testar reboot, queda de energia, falha de internet, DNS, Mercado Pago, InfinitePay e REST.
- [ ] Testar reembolso/chargeback Mercado Pago e revisão manual de estorno InfinitePay.
- [ ] Confirmar retenção e ausência de escrita excessiva na NAND.
- [ ] Documentar rollback.

## Critério de liberação

Todos os testes físicos e de aceitação devem passar. O CI e a imagem Docker não substituem a homologação no E50UG. Não aceitar pagamentos reais de clientes antes da validação completa de rede, certificados, provedor, provisionamento, backup e restauração.
