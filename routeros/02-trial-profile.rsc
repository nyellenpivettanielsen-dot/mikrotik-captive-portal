# Configura o limite de Trial em perfil Hotspot EXISTENTE.
# Antes de executar, substitua hsprof1 pelo nome confirmado em /ip hotspot profile print.
# Não altera login-by, servidores, firewall ou usuários.

:local hsProfile "hsprof1"
:local pids [/ip hotspot profile find where name=$hsProfile]
:if ([:len $pids] = 0) do={ :error ("Perfil Hotspot nao encontrado: " . $hsProfile) }
:local pid [:pick $pids 0]
/ip hotspot profile set $pid trial-uptime-limit=10m trial-uptime-reset=1d
:put ("Trial configurado em " . $hsProfile . ": 10m; reset 1d.")
:put "Habilite o metodo trial em login-by manualmente, preservando os metodos existentes."
:put "O Trial nativo inicia ao clicar no link de Trial, nao quando o cliente solicita um Pix."
