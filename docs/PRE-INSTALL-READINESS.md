# Preparação antes da instalação — E50UG Hotspot Pix

## Objetivo

Deixar o projeto revisado e pronto para uma instalação controlada, sem alterar o MikroTik até que a topologia, o espaço disponível e o plano de recuperação estejam confirmados.

**Estado atual: experimental. Não aceitar pagamentos reais e não habilitar Container em produção.** O CI compila o serviço, mas isso não comprova funcionamento no E50UG físico.

## Topologia desejada

```text
Internet Ethernet do provedor
          |
          v
MikroTik E50UG (roteamento, DHCP, firewall e Hotspot)
          |
          | LAN
          v
Roteador Wi-Fi em modo Access Point / Bridge
          |
          v
Celulares e notebooks dos clientes
```

A porta WAN e a porta LAN não devem ser presumidas. Primeiro inspecionar membros da bridge, listas de interfaces, cliente DHCP, rotas e endereços. O cabo do provedor pode exigir DHCP, PPPoE, IP estático ou vínculo de MAC; confirmar com o provedor antes de configurar a WAN.

O roteador Wi-Fi deve atuar como ponto de acesso: DHCP e NAT próprios desligados, salvo se houver uma decisão de arquitetura diferente. Os clientes precisam receber IP/gateway/DNS do MikroTik e atravessar o Hotspot.

## O que pode ser preparado no GitHub antes de ligar o Wi-Fi

- Revisão do portal, dos scripts e do serviço.
- Testes automatizados, análise estática e build ARMv5.
- Documentação de topologia, instalação, backup e rollback.
- Plano de testes de login, Trial, três sessões, cobrança de teste, renovação e vencimento.
- Revisão de segredos, TLS, CORS, permissões REST e limites de armazenamento.
- Configuração do portal com checkout desativado até homologação.

## O que depende de informações do roteador

- Escolha efetiva de WAN/LAN e bridge.
- Endereçamento da LAN, DHCP, DNS, NAT e firewall.
- Tipo de autenticação WAN e eventual VLAN/PPPoE/MAC binding do provedor.
- Nome e perfil do Hotspot existentes, arquivos atuais e métodos de login.
- IP/hostname, certificados e caminho HTTPS entre clientes, serviço local e RouterOS.
- IP da VETH e regras mínimas para o container alcançar RouterOS REST e Mercado Pago.

Não executar scripts de rede genéricos antes de recolher essas informações. O E50UG já tinha configuração de fábrica parcialmente ativa e arquivos Hotspot existentes no diagnóstico anterior.

## Bloqueio de armazenamento / Container

O diagnóstico anterior encontrou aproximadamente 104,4 MB livres de 128 MB NAND, 512 MB RAM, RouterOS 7.20.8, arquitetura ARM/EN7562CT, sem pacote Container instalado e sem VETH. A documentação MikroTik recomenda armazenamento externo para containers e desaconselha volumes na NAND interna.

Portanto, não basta a imagem ARMv5 compilar. Antes de instalar, medir:
1. tamanho do pacote Container compatível com RouterOS 7.20.8;
2. tamanho da imagem e do root-dir extraído;
3. espaço que precisa permanecer livre para atualizações, logs e operação normal;
4. persistência e escrita do volume;
5. procedimento de recuperação caso o container não inicie.

Se não houver margem segura, parar. Não forçar instalação na NAND. O requisito "sem USB e sem VPS" pode não ser viável para o serviço Pix neste hardware.

## Segurança mínima antes do checkout

- Portal e API exclusivamente HTTPS com certificado confiável para os clientes.
- Access Token Mercado Pago somente no ambiente protegido do serviço.
- REST com usuário dedicado, certificado validado, origem /32 e firewall; nunca usar o administrador principal.
- Não expor Winbox, SSH, API ou REST à rede de clientes nem à WAN.
- Não colocar senha, token, CPF, telefone ou export com dados reais no GitHub.
- Usar credenciais de teste do Mercado Pago até completar a homologação.
- Proteger em conjunto o arquivo de dados e a chave AES; perder a chave impede recuperar as senhas cifradas.
- O serviço atual ainda não tem painel administrativo para trocar a conta Mercado Pago.

## Teste local antes do roteador Wi-Fi

Depois de configurar a LAN e o Hotspot, conectar somente um notebook por cabo à LAN do MikroTik. Confirmar:
1. recebe IP, gateway e DNS corretos;
2. é redirecionado ao portal;
3. login CHAP funciona;
4. Trial funciona após habilitação deliberada;
5. uma conta aceita até três sessões simultâneas e recusa a quarta;
6. o acesso pago só é provisionado depois da confirmação server-side;
7. vencimento, renovação, reboot e perda de internet se comportam corretamente.

O roteador Wi-Fi entra somente depois desses testes por cabo.

## Estado real do produto

Implementado como protótipo: portal de login/checkout, cobrança Pix no backend Go, QR/copia e cola, consulta server-side, cifra de senha, provisionamento REST e worker de vencimento. Não homologado no aparelho físico.

Ainda pendente ou bloqueado: painel administrativo para trocar conta/token, tratamento correto de todos os cenários de estorno/chargeback e renovação, retenção/backup robusto, homologação TLS/VETH/Container, testes de queda de energia e validação de armazenamento.

**Não instalar nem aceitar pagamentos reais até que todos os bloqueios estejam resolvidos e os testes de aceitação aprovados.**
