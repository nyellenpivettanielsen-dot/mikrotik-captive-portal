# Preparação antes da instalação — ErnestoNet / E50UG

## Objetivo

Preparar o E50UG para receber a internet do provedor, controlar o Hotspot, executar o serviço local e distribuir a rede por um roteador Wi-Fi em modo AP/Bridge. Portal, backend e dados ficam no MikroTik; USB é somente backup. Mercado Pago e InfinitePay são provedores financeiros externos acessados por HTTPS.

**Estado: código em integração; não instalado nem homologado no aparelho físico. Não aceitar pagamentos reais de clientes.**

## Topologia desejada

```text
Internet do provedor
        |
        v
MikroTik E50UG — WAN, LAN, DHCP/DNS, firewall, Hotspot e Container
        |
        v
Roteador Wi-Fi em Access Point / Bridge
        |
        v
Celulares e notebooks dos clientes
```

Não presumir WAN/LAN. Confirmar DHCP, PPPoE, IP estático, VLAN ou vínculo MAC com o provedor. O Wi-Fi deve ter DHCP/NAT próprios desligados.

## Diagnóstico conhecido

- E50UG / hEX Refresh, RouterOS 7.20.8 Long-term conforme diagnóstico anterior.
- 512 MB RAM; 128 MB NAND; cerca de 104,4 MB livres no preflight anterior.
- CPU EN7562CT; imagem Container linux/arm/v5.
- Container ainda não instalado; device-mode e NTP precisam ser configurados.
- Arquivos Hotspot preexistentes devem ser preservados antes de substituição.
- Serviços RouterOS habilitados devem ser revisados sem perder acesso WinBox administrativo.

## O que já foi desenvolvido no GitHub

- Portal com cadastro por nome completo, telefone, e-mail e senha; painel do cliente com plano, validade e aparelhos.
- Backend Go ARMv5, pagamentos Mercado Pago Pix e InfinitePay Checkout, painel administrativo e provisionamento RouterOS REST.
- Confirmação server-side: Mercado Pago é consultado pela API; InfinitePay usa retorno/webhook e confirmação no `payment_check`. O browser não declara pagamento aprovado.
- Painel administrativo lista clientes reais e sessões ativas com nome, telefone, e-mail, MAC, IP, hostname DHCP e tempo conectado. Se o roteador não fornece nome do aparelho, mostra “Não identificado pelo roteador”.
- Até três MACs persistentes por conta e três sessões simultâneas.
- Janela de acesso temporário de 10 minutos por MAC para acessar o portal e concluir pagamento. Não é degustação nem plano gratuito.
- Templates RouterOS para perfil pago, janela de pagamento, device-mode, VETH/NAT, REST, NTP, IP Cloud ACME, HTTPS, webhook isolado e backup USB.

## O que ainda depende do aparelho

1. Inspecionar portas, bridge, interface lists, DHCP client/server, rotas, DNS, firewall, serviços, discos e arquivos.
2. Confirmar nome e membros da lista WAN, IP LAN e prefixo NAND persistente.
3. Confirmar pacote Container exato para RouterOS 7.20.8 e medir espaço após extração.
4. Instalar pacote container compatível; habilitar hotspot=yes, container=yes e scheduler=yes em device-mode com confirmação física.
5. Emitir certificado público IP Cloud/ACME e testar exportação para o Container.
6. Configurar VETH/NAT, REST TLS, usuário REST e allowlist administrativa.
7. Confirmar encaminhamento WAN TCP/8444 para webhook InfinitePay; CGNAT impede webhook de entrada.
8. Testar backup e restauração no USB real.

## Limite de armazenamento

A MikroTik recomenda armazenamento externo para volumes Container e desaconselha NAND interna. O requisito deste projeto é manter runtime e dados na NAND e USB somente para backup; isso é uma exceção e traz risco de desgaste. O preflight anterior encontrou cerca de 104,4 MB livres, mas a instalação só pode avançar após medir pacote, extração e margem para atualizações. Se não houver espaço seguro, parar.

## Pagamentos

- Mercado Pago: inserir Access Token no painel /admin e validar com credenciais de teste.
- InfinitePay: inserir InfiniteTag e API Key `inchk_` no painel /admin. O Checkout não oferece sandbox; a primeira validação exige compra real de baixo valor. O cartão permanece disponível mesmo quando o Pix é habilitado.
- O webhook InfinitePay usa listener isolado HTTPS na porta 8444; o template 08 faz o encaminhamento WAN. Se a operadora usar CGNAT, o comprador precisa retornar ao portal para confirmar.
- Outros gateways exigem adaptador específico; não existe chave universal que funcione em qualquer instituição.

## Teste por cabo antes do Wi-Fi

1. Notebook recebe IP/gateway/DNS do MikroTik.
2. Portal abre por HTTPS e login CHAP funciona.
3. Criar servidor Hotspot com routeros/20 depois de confirmar IP e DHCP ativos na LAN.
4. Executar routeros/21 e confirmar a janela de pagamento de 10 minutos por MAC.
5. Confirmar cadastro real, login, nome/MAC/IP/hostname e associação à conta.
6. Testar três aparelhos e rejeição do quarto.
7. Testar Mercado Pago sandbox; testar InfinitePay somente após autorizar uma compra real baixa.
8. Confirmar que só a validação server-side libera 24 horas.
9. Testar renovação, vencimento, bloqueio, restauração, reboot e perda de energia.

O roteador Wi-Fi entra somente depois desses testes por cabo.

## Limite entre código e instalação

O GitHub pode testar código e imagem, mas não confirma espaço físico da NAND, WAN real, device-mode, certificado emitido, IP visto pelo Container, alcance público do webhook ou gravação/restauração USB. Esses itens precisam de teste no equipamento.

**Não instalar em produção nem aceitar pagamentos reais antes de todos os testes físicos e de aceitação.**
