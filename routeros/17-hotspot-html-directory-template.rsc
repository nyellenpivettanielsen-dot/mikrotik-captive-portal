# Aponta o perfil Hotspot para a cópia preservada e atualizada do portal.
# Execute depois de routeros/16-create-local-directories-template.rsc e upload dos arquivos.
# Confirme o perfil Hotspot atual antes de executar.

:local hsProfile "default"
:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }
:local portalDir ($appRoot . "/portal")
:local pids [/ip hotspot profile find where name=$hsProfile]
:if ([:len $pids] = 0) do={ :error ("Perfil Hotspot nao encontrado: " . $hsProfile) }
:if ([:len [/file find where name=$portalDir]] = 0) do={ :error ("Diretorio do portal nao encontrado: " . $portalDir) }
:local pid [:pick $pids 0]
/ip hotspot profile set $pid html-directory=$portalDir
:put ("Portal Hotspot configurado em " . $portalDir)
