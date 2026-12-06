# Decisão de arquitetura — pagamentos Pix sob restrição RouterOS-only

## Contexto
O escopo exige simultaneamente:
1. Todo o runtime dentro do E50UG, NAND interna, sem USB, VPS, PHP, Node, container ou banco externo.
2. Portal público que recebe cadastro, gera Pix Mercado Pago, exibe QR Code/copia e cola, consulta aprovação e provisiona o Hotspot.
3. Access Token privado e troca de conta pelo painel administrativo.
4. Nenhum segredo exposto ao navegador ou ao GitHub.

## Conclusão
Com apenas arquivos estáticos do Hotspot e scripts RouterOS nativos, não há um endpoint de aplicação autenticado para receber os dados do formulário do cliente e devolver uma resposta dinâmica. O RouterOS pode fazer requisições HTTPS de saída com Fetch, mas isso não transforma scripts em uma aplicação HTTP acionável pelo browser.

Chamar a REST API do RouterOS diretamente do JavaScript não resolve: exigiria colocar credenciais no cliente e a API não oferece o suporte CORS/preflight necessário para esse desenho. Não é aceitável criar um usuário REST com privilégios administrativos e embutir sua senha em HTML/JS.

## Opções reais

### Opção 1 — manter RouterOS-only estrito
- Portal de login e Trial nativos.
- Usuários e sessões geridos no RouterOS.
- Operação de pagamento necessariamente manual pelo administrador ou por outro processo confiável fora do portal.
- Não atende ao requisito de Pix self-service totalmente automático nem painel web de troca de token.

### Opção 2 — serviço local de aplicação dentro do roteador
- O portal continua no MikroTik.
- Um processo de aplicação autenticado recebe solicitações e conversa com Mercado Pago.
- O Access Token fica no serviço, não no browser.
- Isso deixa de ser RouterOS nativo puro e requer verificar suporte de CPU/arquitetura, RAM, armazenamento e segurança do E50UG; não presumir que container é viável na NAND.
- Não implementar sem confirmar compatibilidade real do equipamento e política de segurança.

### Opção 3 — serviço externo mínimo
- Um pequeno backend HTTPS gerencia Mercado Pago e fala com o MikroTik por canal autenticado e restrito.
- É a solução mais convencional e robusta, mas viola a preferência “tudo dentro do MikroTik”.

## Decisão atual — opção A em validação
O proprietário escolheu tentar um serviço local dentro do E50UG, sem VPS. Foi adicionado um protótipo Go para ARMv5 que cria cobranças Pix e consulta o status no Mercado Pago. Isso ainda não é um sistema de produção: não provisiona usuários Hotspot, não controla validade de 24h e não oferece painel de troca de conta.

O E50UG usa CPU EN7562CT e suporta apenas imagens arm32v5 no subsistema Container. A MikroTik recomenda armazenamento externo e desaconselha volumes de container na NAND interna. Como o requisito atual não prevê USB, a primeira barreira é confirmar espaço NAND livre, pacote container disponível e tamanho final da imagem. Não ativar containers antes dessa verificação.

## Próximos passos
1. Executar preflight somente leitura e verificar espaço real.
2. Compilar imagem arm32v5 fora do roteador e medir o tamanho.
3. Homologar a criação/consulta Pix com credenciais de teste.
4. Implementar canal restrito do serviço ao RouterOS e provisionamento idempotente.
5. Implementar vencimento absoluto, renovação e painel administrativo com troca de token.
6. Se o espaço NAND for insuficiente ou a operação exigir desgaste/risco inaceitável, interromper a opção A sem alterar o roteador.
