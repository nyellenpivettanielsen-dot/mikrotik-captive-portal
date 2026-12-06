# E50UG Hotspot Pix — preflight somente leitura
# Execute antes de qualquer alteração. Não imprime senhas/tokens.
# Revise/redija IPs, MACs, números de série e dados de clientes antes de compartilhar.

:put "=== SYSTEM RESOURCE (RAM/NAND/ARQUITETURA) ==="
/system resource print
:put "=== ROUTERBOARD ==="
/system routerboard print
:put "=== DEVICE MODE (CONTAINER) ==="
/system device-mode print
:put "=== PACKAGES ==="
/system package print

:put "=== ETHERNET PORTS ==="
/interface ethernet print
:put "=== INTERFACE LISTS AND MEMBERS ==="
/interface list print
/interface list member print detail
:put "=== BRIDGES AND BRIDGE PORTS ==="
/interface bridge print detail
/interface bridge port print detail
:put "=== VETH ==="
/interface veth print detail
:put "=== IP ADDRESSES ==="
/ip address print detail
:put "=== DHCP CLIENT (WAN DISCOVERY) ==="
/ip dhcp-client print detail
:put "=== ROUTES ==="
/ip route print detail
:put "=== DHCP SERVER / POOLS / NETWORKS ==="
/ip dhcp-server print detail
/ip pool print detail
/ip dhcp-server network print detail
:put "=== DNS ==="
/ip dns print
:put "=== DNS STATIC ==="
/ip dns static print detail

:put "=== IP SERVICES (RESTRICTIONS) ==="
/ip service print detail
:put "=== FIREWALL FILTER/NAT ==="
/ip firewall filter print detail
/ip firewall nat print detail

:put "=== HOTSPOT SERVERS ==="
/ip hotspot print detail
:put "=== HOTSPOT SERVER PROFILES ==="
/ip hotspot profile print detail
:put "=== HOTSPOT USER PROFILES ==="
/ip hotspot user profile print detail
:put "=== HOTSPOT USER COUNT ONLY (NO PASSWORDS) ==="
/ip hotspot user print count-only
:put "=== ACTIVE HOTSPOT SESSIONS ==="
/ip hotspot active print detail

:put "=== DISKS / USB (READ ONLY) ==="
/disk print detail
:put "=== FILES (REVIEW NAMES/SIZES; DO NOT SHARE SENSITIVE FILE CONTENT) ==="
/file print detail
:do { /container print detail } on-error={ :put "Container menu unavailable or package not installed" }
:put "=== NTP CLIENT ==="
/system ntp client print
:put "=== PREFLIGHT CONCLUÍDO — nenhuma configuração foi alterada ==="
