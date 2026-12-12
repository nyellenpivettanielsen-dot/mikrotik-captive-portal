# Plano de testes de aceitação

Executar em laboratório, com backup. Não usar pagamentos reais nem ativar em rede pública antes de aprovar todos os testes.

## A. Plataforma e recuperação
- [ ] Confirmar modelo E50UG, RouterOS v7 e arquitetura reportada.
- [ ] Confirmar pacote container compatível com versão e arm32v5.
- [ ] Registrar espaço NAND livre antes/depois; confirmar imagem cabe sem comprometer RouterOS.
- [ ] Confirmar que o portal abre sem depender do GitHub.
- [ ] Confirmar IP Cloud DDNS, certificado ACME válido e renovação automática.
- [ ] Confirmar Hotspot HTTPS com hostname IP Cloud e API HTTPS na porta 8443.
- [ ] Confirmar anúncio captive-portal via DHCP e https-redirect=no.
- [ ] Confirmar que login CHAP usa https://$(hostname)/login, sem POST de credenciais em HTTP.
- [ ] Confirmar exportação do certificado para o Container e restart somente após mudança de fingerprint.
- [ ] Confirmar scheduler de refresh no startup e diariamente.
- [ ] Confirmar que o portal Hotspot usa HTTPS com certificado confiável.
- [ ] Confirmar que a API local usa HTTPS com certificado confiável e rejeita origem HTTP.
- [ ] Confirmar persistência do root-dir após reboot.
- [ ] Confirmar NTP, relógio e fuso.
- [ ] Testar backup/restauração do banco JSON e da chave AES juntos.

## B. Portal, cadastro e autenticação
- [ ] Testar cadastro independente da compra (telefone, e-mail e senha), sem liberar internet.
- [ ] Testar login da conta e exibição do painel com estado do plano, vencimento, tempo restante e aparelhos.
- [ ] Testar login CHAP e redirecionamento para o painel de status após autenticação.
- [ ] Confirmar normalização do telefone em dígitos.
- [ ] Testar senha incorreta e mensagens.
- [ ] Confirmar arquivos JS/CSS locais.
- [ ] Confirmar que o checkout permanece desabilitado sem token Mercado Pago no painel e habilita após configuração válida.
- [ ] Confirmar que REST/Winbox/SSH não são acessíveis pela rede de clientes.

## C. Degustação e bloqueio por pagamento
- [ ] Confirmar que o perfil Hotspot não habilita o método `trial`.
- [ ] Confirmar que não existe botão ou URL de acesso gratuito no portal.
- [ ] Confirmar que usuário cadastrado sem plano não consegue autenticar no Hotspot.
- [ ] Confirmar que o trial expirado retorna ao portal e exige pagamento.
- [ ] Confirmar que pagamento pendente, rejeitado ou expirado não cria usuário Hotspot.
- [ ] Confirmar que acesso vencido é desativado e desconectado pelo worker.

## D. Limite de aparelhos
- [ ] Conectar 1, 2 e 3 dispositivos com a mesma conta.
- [ ] Confirmar rejeição do quarto login.
- [ ] Desconectar um aparelho e confirmar liberação da vaga.
- [ ] Verificar Hotspot Active, Hosts e DHCP Leases.

## E. Pix e provisionamento
- [ ] Usar somente credenciais de teste Mercado Pago.
- [ ] Confirmar valor R$ 15,00 e expiração da cobrança.
- [ ] Conferir QR Code e copia e cola.
- [ ] Validar CPF no servidor e confirmar que não é persistido no banco local.
- [ ] Confirmar que a cobrança Pix expira após 30 minutos.
- [ ] Confirmar Access Token ausente do browser, portal e Git.
- [ ] Confirmar que origem CORS diferente é rejeitada.
- [ ] Confirmar que status é consultado no Mercado Pago, não aceito do browser.
- [ ] Confirmar correspondência de payment ID, external_reference, valor de R$ 15,00 e moeda BRL.
- [ ] Simular resposta perdida na criação e recuperar pelo external_reference.
- [ ] Confirmar criação do usuário Hotspot só após aprovação.
- [ ] Confirmar perfil plano-24h e shared-users=3.
- [ ] Confirmar que usuário preexistente sem conta local é recusado.
- [ ] Confirmar senha cifrada no arquivo local e não retornada na API.
- [ ] Repetir consulta/polling e confirmar que o prazo não é somado duas vezes.
- [ ] Testar pagamento pendente, aprovado, rejeitado, expirado e falha HTTP.
- [ ] Testar falha RouterOS após aprovação e recuperação pelo worker.

## F. Validade e renovação
- [ ] Confirmar vencimento absoluto em 24h desde a aprovação.
- [ ] Renovar antes do vencimento: somar 24h ao vencimento atual.
- [ ] Renovar depois do vencimento: iniciar 24h a partir da nova aprovação.
- [ ] Confirmar desativação e remoção de sessões ao vencer.
- [ ] Reiniciar container/roteador e confirmar que vencimento não é perdido.
- [ ] Testar NTP indisponível e relógio incorreto.
- [ ] Testar duas tentativas simultâneas para o mesmo telefone.
- [ ] Testar que a senha errada não renova a conta.

## G. Painéis e administração\n- [ ] Confirmar que o painel do cliente mostra conta, status, vencimento, tempo restante e até três aparelhos.\n- [ ] Confirmar que o cliente consegue renomear/remover aparelho com senha.\n- [ ] Confirmar que o painel administrativo lista todos os clientes, conexões e cobranças.\n- [ ] Testar bloqueio e desconexão pelo administrador.\n- [ ] Testar liberação manual de 24 horas para conta vencida e reativação de conta bloqueada.\n- [ ] Confirmar configuração do Access Token Mercado Pago no painel administrativo.\n\n## H. Segurança e operação
- [ ] Restringir REST por HTTPS, certificado, IP do container e firewall.
- [ ] Confirmar usuário REST sem grupo full e sem acesso Winbox/SSH.
- [ ] Confirmar que Access Token e senha REST não aparecem em logs/HTML/JS/Git.
- [ ] Testar painel fora da allowlist (404), senha errada (401) e usuário autorizado.
- [ ] Trocar token dentro da mesma conta e confirmar rotação dos pedidos em aberto.
- [ ] Trocar para outra conta e confirmar que pedidos antigos mantêm a credencial cifrada anterior.
- [ ] Confirmar backup seguro da chave AES e do banco.
- [ ] Confirmar limpeza de QR/e-mail/senha transitória após provisionamento e janela de retenção de credenciais.
- [ ] Confirmar que status sem mudança é limitado em memória e não gera gravação JSON a cada polling.
- [ ] Confirmar retenção e ausência de escrita excessiva na NAND.
- [ ] Testar falha de internet, Mercado Pago, DNS e reinício do serviço.
- [ ] Testar reembolso/chargeback do primeiro de vários créditos e confirmar recálculo do prazo.
- [ ] Testar reversão de um crédito quando ainda existe outro crédito válido e confirmar que o acesso continua.
- [ ] Testar reativação/desativação RouterOS e repetição após falha REST.
- [ ] Documentar rollback.

## Critério de liberação
Todos os testes devem passar. A versão atual ainda não está aprovada para produção; homologação física, estados reais de reembolso/chargeback, backup USB e validação TLS/rede permanecem bloqueios.
