# Matriz de requisitos — Hotspot Pix E50UG

| Requisito | Meta | Estado real | Observação |
|---|---|---|---|
| Hospedagem | Dentro do E50UG, sem VPS | Experimental | Container arm32v5; NAND interna não recomendada pela MikroTik |
| Portal | Português, login e checkout | Parcial | Login CHAP e painel Pix; endpoint permanece desativado |
| Preço | R$ 15,00 | Implementado no serviço | 1500 centavos fixos no backend |
| Plano | 24 horas corridas | Protótipo implementado | Timestamp absoluto, não depende de session-timeout |
| Velocidade | Sem limite | Parcial | Perfil sem rate-limit; filas/limites globais do roteador precisam ser inspecionados |
| Até 3 aparelhos | 3 sessões simultâneas | Script criado | shared-users=3 no perfil; não é vínculo permanente por MAC |
| Trial | 10 min, reset 1 dia | Script criado | Trial RouterOS independente da compra Pix |
| Cadastro | Telefone + senha | Protótipo implementado | Usuário criado somente após aprovação; senha cifrada em repouso |
| Pix | Criar cobrança | Protótipo implementado | Mercado Pago API, preço definido no servidor |
| QR Code/copia e cola | Mostrar ao cliente | UI criada, desativada | Requer URL local e homologação |
| Confirmação | Validar pagamento | Protótipo implementado | Serviço consulta Mercado Pago; browser não informa aprovação |
| Provisionamento | Criar usuário após aprovação | Protótipo implementado | REST TLS com usuário dedicado; não testado no hardware |
| Renovação | Somar 24h ao vencimento | Protótipo implementado | Requer mesma senha; não testado em cenários concorrentes/reboot |
| Expiração | Desabilitar e desconectar | Protótipo implementado | Worker periódico; testar NTP e reinicialização |
| Troca de conta MP | Painel administrativo | Implementado no backend/UI | `/admin`, Basic Auth + CIDR; validar TLS e acesso no E50UG |
| Estorno/chargeback | Ledger e recálculo | Implementado no protótipo | Reconciliação periódica; homologar chargeback real e estados do MP |
| Dados | Persistência local | Parcial | JSON durável com fsync/rename; limpeza de dados transitórios; sem banco transacional |
| CI ARMv5 | Testes e imagem | CI configurado | Artefato temporário, sem publicação de imagem |
| Produção | Operação segura | Não aprovado | Depende de preflight, homologação e testes físicos |

## Documentos de preparação
- `docs/PRE-INSTALL-READINESS.md`: topologia e etapas antes da instalação.
- `docs/ADMIN-PANEL-PLAN.md`: requisitos de segurança para o painel administrativo.

## Critérios para liberar produção
Aprovar todos os testes de `docs/ACCEPTANCE-TESTS.md`, confirmar espaço/armazenamento e segurança no E50UG, validar pagamentos com credenciais de teste e concluir painel/chargeback/backup. Não aceitar pagamentos reais antes disso.
