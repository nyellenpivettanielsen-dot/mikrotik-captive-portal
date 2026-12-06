# Plano de testes de aceitação

Executar primeiro em laboratório, com backup do roteador. Não usar pagamentos reais nem ativar em rede pública antes de aprovar todos os testes.

## A. Plataforma e recuperação
- [ ] Confirmar modelo E50UG, RouterOS v7 e arquitetura de CPU.
- [ ] Registrar espaço NAND livre antes/depois do upload.
- [ ] Confirmar que o portal abre sem depender de GitHub.
- [ ] Reiniciar o roteador e verificar persistência de perfis, usuários e dados.
- [ ] Confirmar sincronização NTP e fuso horário.
- [ ] Fazer backup e testar procedimento de restauração.

## B. Autenticação Hotspot
- [ ] Testar login CHAP e PAP conforme métodos configurados.
- [ ] Testar senha incorreta e mensagens de erro.
- [ ] Testar redirecionamento para a URL original.
- [ ] Confirmar que arquivos CSS e md5.js são carregados localmente.
- [ ] Confirmar que a REST API, Winbox e SSH não são acessíveis pela rede de clientes.

## C. Trial
- [ ] Confirmar trial-uptime-limit=10m e trial-uptime-reset=1d.
- [ ] Confirmar que login-by mantém os métodos preexistentes e inclui trial.
- [ ] Testar consumo até 10 minutos e desconexão.
- [ ] Tentar novo Trial no mesmo MAC antes de 24h.
- [ ] Repetir com MAC aleatório habilitado e documentar comportamento.
- [ ] Confirmar que Trial é iniciado pelo link, não presumir que começa ao solicitar Pix.

## D. Limite de aparelhos
- [ ] Criar usuário de teste com shared-users=3.
- [ ] Conectar primeiro, segundo e terceiro dispositivos simultaneamente.
- [ ] Confirmar que o quarto login é rejeitado.
- [ ] Desconectar um aparelho e confirmar que uma vaga é liberada.
- [ ] Verificar Hotspot Active, Hosts e DHCP Leases; comparar MAC/hostname.

## E. Validade e renovação (bloqueado até implementação)
- [ ] Confirmar vencimento absoluto de 24h a partir da aprovação.
- [ ] Confirmar bloqueio e desconexão ao vencer, mesmo com sessão ativa.
- [ ] Confirmar que reboot não estende nem apaga vencimento.
- [ ] Renovar antes do vencimento e confirmar soma de 24h ao vencimento existente.
- [ ] Renovar depois do vencimento e confirmar novo prazo de 24h.
- [ ] Repetir callback/polling e confirmar provisionamento idempotente (sem duplicar prazo).
- [ ] Testar relógio atrasado, NTP indisponível e mudança de fuso.

## F. Serviço local e Mercado Pago (protótipo, não homologado)
- [ ] Confirmar imagem e binário linux/arm/v5 e tamanho final.\n- [ ] Confirmar que a API rejeita origem CORS diferente da origem configurada.\n- [ ] Confirmar que o portal não contém token nem credencial administrativa.\n- [ ] Confirmar que o botão Pix permanece desativado quando a URL da API estiver vazia.\n- [ ] Confirmar que o status aprovado não libera usuário enquanto provisionamento não estiver concluído.\n- [ ] Criar cobrança Pix em credenciais de teste.
- [ ] Conferir valor e descrição no Mercado Pago.
- [ ] Exibir QR Code e copia e cola sem expor Access Token.
- [ ] Confirmar pagamento consultando API diretamente pelo componente confiável.
- [ ] Rejeitar status forjado pelo navegador.
- [ ] Testar pagamento pendente, aprovado, cancelado, expirado e erro HTTP.
- [ ] Confirmar que um pagamento só libera o usuário uma vez.
- [ ] Trocar credenciais no painel e confirmar que segredo não aparece em HTML, JS, URL, logs ou Git.

## G. Segurança e operação
- [ ] Confirmar que o Access Token não está no repositório, portal ou export.
- [ ] Confirmar firewall restrito à rede administrativa.
- [ ] Confirmar HTTPS com validação de certificado para APIs externas e administração.
- [ ] Confirmar que falha do GitHub não interrompe Hotspot.
- [ ] Confirmar logs sem dados sensíveis e sem escrita excessiva na NAND.
- [ ] Documentar rollback.

## Critério de liberação
O sistema só pode ser considerado pronto quando todos os testes aplicáveis estiverem aprovados e os itens bloqueados por arquitetura tiverem uma solução aprovada. Atualmente, os grupos E e F não estão implementados.
