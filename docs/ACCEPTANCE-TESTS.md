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
- [ ] Confirmar que form login, CHAP e link Trial usam https://$(hostname)/login, sem POST de credenciais em HTTP.
- [ ] Confirmar exportação do certificado para o Container e restart somente após mudança de fingerprint.
- [ ] Confirmar scheduler de refresh no startup e diariamente.
- [ ] Confirmar que o portal Hotspot usa HTTPS com certificado confiável.
- [ ] Confirmar que a API local usa HTTPS com certificado confiável e rejeita origem HTTP.
- [ ] Confirmar persistência do root-dir após reboot.
- [ ] Confirmar NTP, relógio e fuso.
- [ ] Testar backup/restauração do banco JSON e da chave AES juntos.

## B. Portal e autenticação
- [ ] Testar login CHAP e redirecionamento.
- [ ] Confirmar normalização do telefone em dígitos.
- [ ] Testar senha incorreta e mensagens.
- [ ] Confirmar arquivos JS/CSS locais.
- [ ] Confirmar que o checkout permanece desabilitado sem token Mercado Pago no painel e habilita após configuração válida.
- [ ] Confirmar que REST/Winbox/SSH não são acessíveis pela rede de clientes.

## C. Trial
- [ ] Confirmar trial-uptime-limit=10m e trial-uptime-reset=1d.
- [ ] Preservar métodos existentes de login ao incluir trial.
- [ ] Testar desconexão aos 10 minutos e reincidência por MAC.
- [ ] Testar MAC randomization.
- [ ] Confirmar que Trial é independente do fluxo de pagamento.

## D. Limite de aparelhos
- [ ] Conectar 1, 2 e 3 dispositivos com a mesma conta.
- [ ] Confirmar rejeição do quarto login.
- [ ] Desconectar um aparelho e confirmar liberação da vaga.
- [ ] Verificar Hotspot Active, Hosts e DHCP Leases.

## E. Pix e provisionamento
- [ ] Usar somente credenciais de teste Mercado Pago.
- [ ] Confirmar valor inicial R$ 15,00 (e testar alteração pelo painel) e expiração da cobrança.
- [ ] Conferir QR Code e copia e cola.
- [ ] Validar CPF no servidor e confirmar que não é persistido no banco local.
- [ ] Confirmar que a cobrança Pix expira após 30 minutos.
- [ ] Confirmar Access Token ausente do browser, portal e Git.
- [ ] Confirmar que origem CORS diferente é rejeitada.
- [ ] Confirmar que status é consultado no Mercado Pago, não aceito do browser.
- [ ] Confirmar correspondência de payment ID, external_reference, valor congelado no pedido e moeda BRL; testar mudança do preço enquanto há Pix pendente.
- [ ] Simular resposta perdida na criação e recuperar pelo external_reference.
- [ ] Confirmar criação do usuário Hotspot só após aprovação.
- [ ] Confirmar perfil plano-30d e shared-users=3.
- [ ] Confirmar que usuário preexistente sem conta local é recusado.
- [ ] Confirmar senha cifrada no arquivo local e não retornada na API.
- [ ] Repetir consulta/polling e confirmar que o prazo não é somado duas vezes.
- [ ] Testar pagamento pendente, aprovado, rejeitado, expirado e falha HTTP.
- [ ] Testar falha RouterOS após aprovação e recuperação pelo worker.

## F. Validade e renovação
- [ ] Confirmar vencimento absoluto em 30 dias desde a aprovação.
- [ ] Renovar antes do vencimento: somar 30 dias ao vencimento atual.
- [ ] Renovar depois do vencimento: iniciar 30 dias a partir da nova aprovação.
- [ ] Confirmar desativação e remoção de sessões ao vencer.
- [ ] Reiniciar container/roteador e confirmar que vencimento não é perdido.
- [ ] Testar NTP indisponível e relógio incorreto.
- [ ] Testar duas tentativas simultâneas para o mesmo telefone.
- [ ] Testar que a senha errada não renova a conta.

## G. Segurança e operação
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
