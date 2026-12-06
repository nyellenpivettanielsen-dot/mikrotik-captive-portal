# Decisão de arquitetura — serviço local no E50UG

## Decisão do proprietário
Tentar a opção A: executar o serviço de pagamentos dentro do MikroTik, sem VPS. O runtime usa Container do RouterOS, mas isso não equivale a RouterOS nativo puro e depende de compatibilidade e armazenamento.

## Compatibilidade conhecida
- E50UG / hEX Refresh: EN7562CT, 2 núcleos a 950 MHz, 512 MB RAM, 128 MB NAND.
- A documentação MikroTik informa que EN7562CT aceita somente imagens arm32v5 no Container.
- A MikroTik recomenda armazenamento externo e desaconselha usar a NAND interna para volumes de container.
- Este projeto não assume USB. Portanto, só avançar se o diagnóstico confirmar espaço suficiente, pacote disponível e tamanho da imagem com margem segura.

## Implementação no GitHub
O protótipo Go:
- cria pagamentos Pix de R$ 15,00 via Mercado Pago;
- retorna QR Code/copia e cola e consulta status pelo backend;
- cifra senhas de clientes em repouso com AES-256-GCM;
- usa REST RouterOS por HTTPS com validação de certificado;
- provisiona usuário Hotspot após aprovação;
- renova o vencimento somando 24h ao prazo atual, ou iniciando novo prazo se expirado;
- desabilita o usuário e desconecta sessões quando vence;
- persiste pedidos/contas em JSON no volume local e retoma processamento após reinício.

O portal tem UI de checkout, mas a URL da API permanece vazia e o botão desativado até validar rede, firewall, CORS e certificado. O status aprovado só informa acesso liberado quando o serviço confirma provisionamento.

## Riscos e controles
- O container roda como root para gravar no volume persistente.
- O usuário REST precisa de read,write,api,rest-api. A permissão write é ampla; restringir usuário por IP /32, www-ssl available-from, firewall e certificado TLS.
- Segredos ficam no ambiente do container, nunca no browser ou Git.
- A senha Hotspot é cifrada com AES-GCM; chave e banco precisam ser copiados juntos.
- JSON local não é banco transacional e precisa de retenção, backup e teste de falha elétrica.
- Estornos/chargebacks ainda não revogam automaticamente o acesso.
- Painel administrativo para trocar conta Mercado Pago ainda não existe.

## Próximos passos
1. Executar preflight somente leitura e verificar espaço NAND.
2. Confirmar pacote container e compilar imagem arm32v5 fora do roteador.
3. Validar VETH, firewall, HTTPS/REST e certificados com usuário dedicado.
4. Homologar pagamento de teste, provisionamento, renovação, expiração e reboot.
5. Implementar painel administrativo e fluxo de estorno antes de produção.
6. Se o espaço NAND for insuficiente ou o risco for inaceitável, interromper a opção A sem alterar o equipamento.
