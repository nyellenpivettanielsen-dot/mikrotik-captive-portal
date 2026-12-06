# Especificação do painel administrativo Mercado Pago

## Objetivo

Permitir que o administrador altere a conta Mercado Pago usada pelo serviço sem editar arquivos do portal, sem colocar Access Token no GitHub e sem reiniciar manualmente o Container.

## Estado

**Não implementado.** Este documento define requisitos para uma implementação futura; não representa um painel já disponível.

## Requisitos obrigatórios

1. A interface administrativa deve ficar em hostname/rota própria e ser acessível somente pela rede administrativa, nunca pela rede Hotspot de clientes ou WAN.
2. HTTPS com certificado confiável é obrigatório.
3. Autenticação administrativa separada das contas de clientes; senha longa, proteção contra tentativas repetidas, sessão curta e encerramento explícito.
4. Não usar a conta REST RouterOS nem o login do Hotspot como credencial do painel.
5. Access Token deve ser enviado somente por HTTPS ao backend, nunca devolvido ao navegador, exibido novamente, escrito em logs ou armazenado em texto puro.
6. Persistir o token cifrado com chave de gestão separada e protegida; definir backup/rotação/recuperação da chave antes da implantação.
7. Exibir apenas metadados não secretos: ambiente de teste/produção, data da última alteração e, quando suportado pelo Mercado Pago, identificação não sensível da conta.
8. Registrar auditoria sem conteúdo secreto: administrador, data, ação e resultado.
9. Validar o token no Mercado Pago antes de ativá-lo.
10. Não trocar a credencial ativa enquanto existirem cobranças pendentes ou reconciliações necessárias, a menos que o sistema mantenha de forma segura a credencial correta por cobrança.
11. Ter procedimento de rollback para a credencial anterior, sem registrá-la em logs.
12. O painel não pode editar preço, vencimento ou status de pagamento enviados pelo browser; esses valores continuam definidos no backend.

## Questões que precisam ser resolvidas antes de codificar

- Como identificar com segurança o administrador inicial sem credencial padrão embutida.
- Como restringir a rota ao segmento administrativo quando a topologia real e o IP de gestão forem conhecidos.
- Como armazenar e recuperar a chave de cifragem do token sem depender de um arquivo de texto no Git.
- Como lidar com pagamentos pendentes e históricos ao alternar de conta Mercado Pago.
- Como trocar credencial sem derrubar consultas de pagamentos existentes.
- Como testar o painel sem usar token real.

## Critério de aceite

O painel só será considerado pronto quando testes comprovarem autenticação, bloqueio de origem não administrativa, TLS, validação do token, ausência do segredo em respostas/logs/arquivos públicos, auditoria, rotação e continuidade de cobranças pendentes.

**Não implementar um formulário simples que grave Access Token em texto puro, em JavaScript, no JSON público ou em variável acessível ao portal.**
