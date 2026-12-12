# INICIA o Container depois que o import TAR terminar.
# Execute somente quando /container print mostrar status=stopped.
# Se ainda estiver importing/extracting, aguarde e execute novamente.

:local containerName "hotspot-pix-service"
:local cids [/container find where name=$containerName]
:if ([:len $cids] = 0) do={ :error "Container nao encontrado; execute script 18." }
:local cid [:pick $cids 0]
:local state [/container get $cid status]
:if ($state != "stopped") do={ :error ("Container nao esta stopped; status atual: " . $state) }
/container start $cid
:delay 5s
/container print detail where name=$containerName
:put "Confira status=running e depois teste https://<dns-name-ip-cloud>:8443/healthz."
