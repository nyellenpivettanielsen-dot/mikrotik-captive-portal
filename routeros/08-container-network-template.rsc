# TEMPLATE DE REDE DO CONTAINER — ALTERA bridge, VETH, NAT e firewall.
# NÃO EXECUTAR até conferir /interface list member, /ip address, /ip route e /ip firewall.
# Endereço LAN 192.168.88.1/24 foi visto no preflight anterior; confirme se ainda existe.
# Sub-rede privada do Container 172.31.255.0/29; confirme ausência de conflito.
# WAN deve estar corretamente incluída na interface list WAN antes da execução.

:local wanList "WAN"
:local lanGateway "192.168.88.1/24"
:local lanAddress "192.168.88.1"
:local pixNet "172.31.255.0/29"
:local routerPixIP "172.31.255.1/29"
:local containerPixIP "172.31.255.2/29"
:local containerIP "172.31.255.2"
:local bridgeName "br-pix"
:local vethName "veth-pix"

:if ([:len [/interface list find where name=$wanList]] = 0) do={ :error "Interface list WAN nao existe; confira a WAN antes." }
:if ([:len [/interface list member find where list=$wanList]] = 0) do={ :error "Interface list WAN nao tem membros; configure o provedor antes." }
:if ([:len [/ip address find where address=$lanGateway]] = 0) do={ :error "Gateway LAN esperado 192.168.88.1/24 nao encontrado; ajuste o template." }
:if ([:len [/ip address find where address~"172.31.255."]] > 0) do={ :error "Endereco 172.31.255.x ja existe; escolha outra sub-rede." }
:if ([:len [/ip route find where dst-address=$pixNet]] > 0) do={ :error "Rota para a sub-rede do Container ja existe; escolha outra sub-rede." }
:if ([:len [/interface bridge find where name=$bridgeName]] > 0) do={ :error "Bridge br-pix ja existe; revise antes de executar novamente." }
:if ([:len [/interface veth find where name=$vethName]] > 0) do={ :error "VETH veth-pix ja existe; revise antes de executar novamente." }

# Bridge privada e interface virtual do Container.
/interface bridge add name=$bridgeName protocol-mode=none comment="Hotspot Pix private container network"
/interface veth add name=$vethName address=$containerPixIP gateway=172.31.255.1
/interface bridge port add bridge=$bridgeName interface=$vethName
/ip address add address=$routerPixIP interface=$bridgeName comment="Hotspot Pix container gateway"

# O Container usa DNS publico configurado no proprio container; nao precisa abrir DNS no input do RouterOS.
# O allow-remote-requests=yes abaixo serve aos clientes Hotspot e fica protegido pelo firewall input LAN.
:do { /ip dns set allow-remote-requests=yes } on-error={ :put "Confira manualmente /ip dns allow-remote-requests." }

# REST HTTPS do Container para o RouterOS.
/ip firewall filter add chain=input action=accept src-address=$containerIP dst-address=172.31.255.1 protocol=tcp dst-port=443 place-before=0 comment="Hotspot Pix: RouterOS REST from container"

# Saída do Container para os provedores de pagamento e DNS via WAN.
/ip firewall nat add chain=srcnat action=masquerade src-address=$pixNet out-interface-list=$wanList comment="Hotspot Pix: container outbound NAT"

# API local: clientes chegam ao IP LAN do MikroTik na porta 8443; destino é a VETH.
/ip firewall nat add chain=dstnat action=dst-nat dst-address=$lanAddress protocol=tcp dst-port=8443 to-addresses=$containerIP to-ports=8443 comment="Hotspot Pix: local API"
/ip firewall filter add chain=forward action=accept src-address=192.168.88.0/24 dst-address=$containerIP protocol=tcp dst-port=8443 connection-nat-state=dstnat place-before=0 comment="Hotspot Pix: allow LAN to local API"

# Webhook InfinitePay: porta pública isolada, encaminhada a um listener HTTPS
# que expõe exclusivamente /api/v1/webhooks/infinitepay (não o painel/admin).
# Requer IP público alcançável; CGNAT impede conexões de entrada.
/ip firewall nat add chain=dstnat in-interface-list=$wanList protocol=tcp dst-port=8444 action=dst-nat to-addresses=$containerIP to-ports=8444 comment="ErnestoNet: InfinitePay webhook only"
/ip firewall filter add chain=forward action=accept in-interface-list=$wanList dst-address=$containerIP protocol=tcp dst-port=8444 connection-nat-state=dstnat place-before=0 comment="ErnestoNet: allow isolated payment webhook"

# Clientes não autenticados precisam alcançar somente a API local para gerar/consultar Pix.
/ip hotspot walled-garden ip add action=accept dst-address=$lanAddress protocol=tcp dst-port=8443 comment="Hotspot Pix: allow local payment API"

:put "Rede privada do Container criada. Confirme bridge, VETH, enderecos, NAT e firewall."
:put "Ainda faltam certificado REST, usuario REST, certificado publico da API e DNS."
