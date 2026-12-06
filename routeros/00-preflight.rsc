# E50UG Hotspot Pix — preflight somente leitura
# Execute antes de qualquer alteração. Não imprime senhas/tokens.
# Não envia a saída sem revisar IPs, MACs, nomes de clientes e identificadores.

:put "=== SYSTEM RESOURCE (RAM/NAND/ARQUITETURA) ==="
/system resource print
:put "=== ROUTERBOARD ==="
/system routerboard print
:put "=== DEVICE MODE (CONTAINER) ==="
/system device-mode print
:put "=== PACKAGES ==="
/system package print
:put "=== CONTAINER CONFIG/EXISTING CONTAINERS ==="
/container config print
/container print detail
:put "=== VETH / BRIDGES / IP ADDRESSES ==="
/interface veth print detail
/interface bridge print detail
/ip address print detail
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
:put "=== FREE NAND FILE LIST ==="
/file print
:put "=== NTP CLIENT ==="
/system ntp client print
:put "=== PREFLIGHT CONCLUÍDO — nenhuma configuração foi alterada ==="
