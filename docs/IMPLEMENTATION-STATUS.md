# Estado de implementação

## Requisitos confirmados
- MikroTik E50UG / RouterOS v7.
- Somente NAND interna, sem USB, container, VPS ou banco externo.
- Plano de R$ 15,00 por 24 horas corridas.
- Até 3 sessões simultâneas por usuário.
- Sem limite de banda configurado pelo projeto.
- Trial pretendido de 10 minutos, com reset em 1 dia.
- Cadastro por telefone e senha.
- Renovação sem criar nova identidade de cliente.
- Painel administrativo com troca simples de conta Mercado Pago.
- GitHub para versionamento; operação do Hotspot independente do GitHub.

## Implementado no repositório (não significa validado no roteador)
- hotspot/login.html: portal em português, autenticação CHAP e aba de Trial condicional.
- hotspot/css/style.css: folha de estilos baseada no template Uvatis.
- hotspot/md5.js: suporte CHAP do template de origem.
- routeros/00-preflight.rsc: diagnóstico somente leitura.
- routeros/01-hotspot-profile.rsc: perfil idempotente com 3 sessões, timeout de sessão de 1 dia e sem rate-limit.
- routeros/02-trial-profile.rsc: define limite Trial no perfil Hotspot existente; requer ajustar o nome do perfil e habilitar trial preservando os métodos atuais.
- routeros/03-walled-garden-mercadopago.rsc: regras opcionais e amplas; revisar e só usar se forem necessárias.
- routeros/04-admin-security-template.rsc: procedimento comentado para trocar o administrador com segurança.
- docs/DEPLOYMENT.md: implantação controlada e rollback.
- docs/FEASIBILITY.md: limites técnicos.
- docs/REQUIREMENTS-MATRIX.md: matriz de requisitos.
- docs/ACCEPTANCE-TESTS.md: plano de testes.
- docs/ARCHITECTURE-DECISION.md: decisão sobre o bloqueio de backend/pagamentos.

## Protótipo de serviço local adicionado nesta branch
- local-service/: API Go experimental compilável para linux/arm/v5.\n- hotspot/pix-config.js e hotspot/pix-checkout.js: configuração de endpoint vazia por padrão, formulário/QR/polling previstos; o botão fica desativado até configurar a URL.\n- hotspot/login.html: painel Pix experimental, sem liberação automática após aprovação.\n- .github/workflows/local-service.yml: CI para sintaxe JS, testes Go, vet e cross-build ARMv5.
- Criação de cobrança Pix de R$ 15,00 via Mercado Pago e consulta direta do status pelo serviço.
- Resposta pública inclui QR Code/copia e cola, sem expor Access Token.
- CORS por origem exata, limite básico por IP, armazenamento JSON local atômico.
- Dockerfile multi-stage com imagem final scratch.
- Cliente REST TLS para provisionar usuários Hotspot, renovar prazo absoluto de 24h e desabilitar/desconectar sessões vencidas; ainda não homologado no E50UG físico.\n- Senhas de cliente cifradas em repouso com AES-256-GCM; senha e token não retornam ao browser.\n- Usuários já existentes no RouterOS sem conta correspondente no armazenamento local são recusados para migração administrativa.\n- Painel de troca de conta Mercado Pago continua pendente; não instalar em produção.

## Não implementado / não validado
- Criação de cobrança Pix iniciada pelo cliente no portal.
- Exibição dinâmica do QR Code e Pix copia e cola.
- Polling seguro de pagamento e validação server-side.
- Armazenamento seguro de Access Token e troca de conta pelo painel.
- Provisionamento automático após pagamento aprovado.
- Expiração absoluta após 24 horas corridas.
- Renovação transacional com reset de vencimento.
- Painel administrativo funcional com persistência.
- Testes no E50UG físico, reboot, NAND e quatro dispositivos.

## Bloqueio arquitetural
RouterOS nativo pode hospedar arquivos, executar scripts e realizar HTTPS de saída, mas não fornece um backend HTTP genérico para receber o POST do formulário do cliente e devolver respostas dinâmicas. A REST API RouterOS não deve ser chamada pelo JavaScript público: exporia credenciais e a documentação não oferece CORS/preflight para esse fluxo.

O Mercado Pago exige Access Token privado. Sem um canal de execução seguro entre browser e script, não é possível entregar o fluxo completo de cobrança automática mantendo somente HTML estático + RouterOS nativo. Não simular a confirmação no cliente nem aceitar status enviado pelo navegador.

## Próximo passo obrigatório
Executar routeros/00-preflight.rsc no roteador e enviar saída redigida. Em seguida, validar os scripts de perfil e Trial num ambiente de teste antes de produção. A conclusão do módulo Pix exige decisão explícita: aceitar um pequeno serviço local autenticado (o que já não é RouterOS nativo puro) ou aceitar operação manual pelo administrador.
