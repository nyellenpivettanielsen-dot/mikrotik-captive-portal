# Cria/atualiza o perfil de usuários do plano.
# NÃO cria usuários, NÃO habilita Trial, NÃO altera servidor Hotspot nem firewall.
# Faça backup: /export file=before-hotspot-pix
# Sem rate-limit = sem limite de banda imposto por este perfil.

:local profileName "plano-24h"

:if ([:len [/ip hotspot user profile find where name=$profileName]] = 0) do={
    /ip hotspot user profile add name=$profileName shared-users=3 session-timeout=1d add-mac-cookie=no comment="Hotspot Pix - 3 sessoes - sem rate limit"
    :put ("Perfil " . $profileName . " criado.")
} else={
    /ip hotspot user profile set [/ip hotspot user profile find where name=$profileName] shared-users=3 session-timeout=1d rate-limit="" add-mac-cookie=no comment="Hotspot Pix - 3 sessoes - sem rate limit"
    :put ("Perfil " . $profileName . " atualizado.")
}

:put "ATENCAO: session-timeout=1d limita cada sessao, nao e validade absoluta desde o pagamento."
:put "NAO configure limit-uptime=1d como substituto de 24 horas corridas."
:put "Perfil pronto. Ainda nao existe fluxo Pix de producao nem provisionamento automatico."
