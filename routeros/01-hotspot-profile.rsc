# Cria/atualiza o perfil de usuários do plano.
# NÃO cria usuários, NÃO habilita servidor Hotspot nem altera firewall.
# Faça backup: /export file=before-hotspot-pix
# Sem rate-limit = sem limite de banda imposto por este perfil.

:local profileName "plano-30d"

:if ([:len [/ip hotspot user profile find where name=$profileName]] = 0) do={
    /ip hotspot user profile add name=$profileName shared-users=3 session-timeout=0s add-mac-cookie=no comment="Hotspot Pix - 3 sessoes - sem rate limit"
    :put ("Perfil " . $profileName . " criado.")
} else={
    /ip hotspot user profile set [/ip hotspot user profile find where name=$profileName] shared-users=3 session-timeout=0s rate-limit="" add-mac-cookie=no comment="Hotspot Pix - 3 sessoes - sem rate limit"
    :put ("Perfil " . $profileName . " atualizado.")
}

:put "ATENCAO: session-timeout=0s nao aplica limite por sessao, nao e validade absoluta desde o pagamento."
:put "NAO use session-timeout ou limit-uptime como substituto do vencimento absoluto mantido pelo servico."
:put "Perfil pronto. O provisionamento Pix do projeto ainda depende da instalacao e homologacao do servico local."
