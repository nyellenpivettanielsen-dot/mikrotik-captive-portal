# E50UG Hotspot Pix — preflight somente leitura
# Execute antes de qualquer alteração. Não imprime senhas/tokens.

:put "=== SYSTEM RESOURCE ==="
/system resource print
:put "=== ROUTERBOARD ==="
/system routerboard print
:put "=== PACKAGES ==="
/system package print
:put "=== HOTSPOT SERVERS ==="
/ip hotspot print detail
:put "=== HOTSPOT SERVER PROFILES ==="
/ip hotspot profile print detail
:put "=== HOTSPOT USER PROFILES ==="
/ip hotspot user profile print detail
:put "=== HOTSPOT USERS (sem senhas) ==="
/ip hotspot user print detail without-paging
:put "=== FREE NAND ==="
/file print
:put "=== NTP CLIENT ==="
/system ntp client print
:put "=== PREFLIGHT CONCLUÍDO — nenhuma configuração foi alterada ==="
