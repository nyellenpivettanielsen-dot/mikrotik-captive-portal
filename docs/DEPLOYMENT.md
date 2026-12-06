# Implantação controlada no E50UG

## Estado atual

O repositório contém um **protótipo funcional em código**, incluindo criação de cobrança Pix, consulta server-side, provisionamento e vencimento absoluto. Isso não significa que esteja pronto para produção: nada foi instalado nem homologado no E50UG físico, e o checkout permanece desativado no portal.

**Não aceitar pagamentos reais e não habilitar Container em produção.**

## Etapa 0 — preservar o equipamento

1. Não resetar o MikroTik.
2. Criar backup binário e export textual em local seguro.
3. Executar somente `routeros/00-preflight.rsc`.
4. Inspecionar também portas Ethernet, bridge ports, interface lists, DHCP client, rotas e DNS.
5. Confirmar com o provedor se a WAN usa DHCP, PPPoE, IP estático, VLAN ou vínculo de MAC.
6. Inspecionar os arquivos Hotspot já existentes antes de copiar ou substituir qualquer arquivo.

O preflight é somente leitura. Redigir números de série, MACs, IPs públicos e dados de clientes antes de compartilhar a saída.

## Etapa 1 — topologia e rede

Topologia desejada:

```text
Internet Ethernet do provedor
          |
          v
MikroTik E50UG (WAN + LAN/Hotspot)
          |
          v
Roteador Wi-Fi em modo Access Point / Bridge
          |
          v
Dispositivos dos clientes
```

Não presumir que ether1 é WAN ou que ether2 é LAN até conferir a configuração real. Definir WAN/LAN, bridge, DHCP, DNS, NAT e firewall com base na saída do aparelho. O AP deve deixar DHCP e NAT próprios desligados para que os clientes recebam endereços e gateway do MikroTik.

## Etapa 2 — Hotspot local

1. Confirmar interface LAN, endereço, pool DHCP e DNS.
2. Confirmar se já existe Hotspot; não criar um segundo servidor sobre a mesma interface.
3. Fazer cópia dos arquivos atuais antes de transferir o portal.
4. Confirmar os métodos `login-by` e o perfil efetivamente utilizado.
5. Configurar `plano-24h` com `shared-users=3`; não usar `session-timeout=1d` como substituto da validade comercial.
6. Configurar Trial de 10 minutos / reset em 1 dia apenas depois de preservar os métodos de autenticação existentes.
7. Testar login, Trial e 1/2/3/4 sessões usando um notebook por cabo, antes de ligar o AP.

## Etapa 3 — serviço Pix local

O serviço Go usa imagem linux/arm/v5, HTTPS, Mercado Pago server-side e REST RouterOS. O E50UG reportou EN7562CT, 512 MB RAM e NAND de 128 MB; o diagnóstico anterior encontrou cerca de 104,4 MB livres, sem pacote Container instalado e sem VETH.

A documentação MikroTik recomenda armazenamento externo e desaconselha volumes de Container na NAND interna. **Não instalar** até medir o tamanho do pacote, imagem extraída, root-dir, banco e certificados, manter margem livre e aprovar um plano de recuperação. Se não couber com segurança, interromper a opção local sem forçar a NAND.

Antes de ativar Container também é necessário verificar o procedimento de confirmação física exigido pelo RouterOS/device-mode. Não iniciar essa etapa remotamente nem sem backup e acesso físico.

## Etapa 4 — segurança e conectividade

- Portal e API somente HTTPS com certificados confiáveis para os clientes.
- A URL em `hotspot/pix-config.js` deve permanecer vazia até validar DNS, certificado, VETH, rotas, firewall e CORS.
- Access Token Mercado Pago apenas no ambiente protegido do serviço.
- REST apenas por HTTPS, com certificado validado e usuário dedicado; nunca usar o administrador principal.
- Restringir a conta REST ao IP /32 do container e restringir `www-ssl`/firewall.
- Não expor Winbox, SSH, API ou REST à WAN ou à rede de clientes.
- Não enviar senhas, tokens, CPFs, telefones ou exports sensíveis ao GitHub.
- Usar credenciais de teste do Mercado Pago até concluir a homologação.

O painel `/admin` permite validar e trocar Access Token. O token atual e os tokens por pedido ficam cifrados no state.json; configure `ADMIN_PASSWORD` e `ADMIN_ALLOWED_CIDRS` com IPs administrativos, nunca com a rede Hotspot de clientes.\n\n## Etapa 5 — homologação

Seguir integralmente `docs/ACCEPTANCE-TESTS.md`. Incluir pelo menos:
- cadastro e autenticação CHAP;
- até três sessões simultâneas e rejeição da quarta;
- Trial e comportamento com MAC aleatório;
- Pix pendente/aprovado/rejeitado/expirado;
- provisionamento somente após confirmação server-side;
- renovação antecipada e após vencimento;
- estorno/chargeback;
- reinício do serviço/roteador, NTP e perda de internet;
- backup e restauração conjunta do banco e da chave AES.

## Limitações conhecidas

- O painel administrativo para trocar conta/token Mercado Pago ainda não existe.
- O tratamento de estorno/chargeback e a linha do tempo de renovações precisam de revisão e testes adicionais.
- O JSON local não é banco transacional e ainda não tem retenção automatizada robusta.
- O serviço roda como root dentro do container.
- A instalação e o desempenho no E50UG físico ainda não foram testados.

Acompanhe `docs/PRE-INSTALL-READINESS.md` e `docs/IMPLEMENTATION-STATUS.md`. O checkout só deve ser habilitado depois de todos os bloqueios e testes resolvidos.
