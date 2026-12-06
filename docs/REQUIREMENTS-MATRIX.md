# Matriz de requisitos — Hotspot Pix E50UG

| Requisito | Meta | Estado real | Observação |
|---|---|---|---|
| Hospedagem | NAND interna, sem USB/VPS | Parcial | Arquivos pequenos podem ser hospedados; validar espaço livre no equipamento |
| Portal em português | Cadastro/login/trial | Parcial | Login e Trial condicional implementados; sem cadastro transacional |
| Preço | R$ 15,00 | Definido | Valor não está ligado a uma cobrança real |
| Plano | 24 horas corridas | Pendente | session-timeout não equivale à validade comercial |
| Velocidade | Sem limite | Parcial | Perfil não define rate-limit; filas e limites globais existentes precisam ser inspecionados |
| Até 3 aparelhos | 3 sessões simultâneas | Parcial | shared-users=3 limita sessões simultâneas do mesmo usuário, não garante vínculo permanente por MAC |
| Trial | 10 minutos, reset 1 dia | Script criado | Trial padrão é iniciado pelo link de Trial, não pelo clique de solicitar Pix |
| Novo cadastro | Telefone + senha | Pendente | Requer canal seguro de criação e validação |
| Pix QR Code | Gerar cobrança Mercado Pago | Protótipo local | API Go cria cobrança e devolve QR; painel visual adicionado, mas desativado até configurar endpoint e homologar |
| Pix copia e cola | Exibir payload | Protótipo local | Painel visual prevê copia e cola; endpoint ainda não configurado |
| Confirmação | Polling/status approved | Protótipo local | Serviço consulta API MP; ainda não aciona liberação de acesso |
| Provisionamento | Criar usuário após aprovação | Protótipo implementado | REST TLS cria/atualiza usuário após consulta server-side; requer homologação física e usuário REST dedicado |
| Renovação | Somar 24h ao vencimento atual | Pendente | Exige persistência transacional e timestamp absoluto |
| Troca de conta MP | Painel admin | Pendente/bloqueado | Página estática não pode salvar segredo com segurança sem backend |
| Administração | Clientes, pagamentos, dispositivos | Parcial | RouterOS Winbox já mostra sessões/leases; painel próprio ainda não existe |
| Atualização | GitHub | Parcial | Branch e PR criados; atualização no roteador deve ser manual e autenticada |
| Independência | Operar sem GitHub | Definido | GitHub não deve participar do runtime |

## Critérios para declarar pronto
Nenhum item financeiro pode ser marcado como concluído sem teste real em ambiente de homologação e confirmação server-side. Ver docs/ACCEPTANCE-TESTS.md.
