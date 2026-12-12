# Cria o servidor Hotspot na interface LAN escolhida.
# Execute SOMENTE depois de confirmar IP LAN, DHCP server e interface AP/Bridge.
# Ajuste hsInterface para o nome confirmado no preflight.
# O perfil default já existe e é configurado pelos templates 02/13/17.

:local hsName "hotspot-pix"
:local hsInterface "bridge"
:local hsProfile "default"

:if ([:len [/interface find where name=$hsInterface]] = 0) do={ :error ("Interface LAN nao encontrada: " . $hsInterface) }
:if ([:len [/ip address find where interface=$hsInterface]] = 0) do={ :error ("Interface sem IP LAN: " . $hsInterface) }
:if ([:len [/ip dhcp-server find where interface=$hsInterface and disabled=no]] = 0) do={ :error ("Nao existe DHCP server ativo na interface " . $hsInterface . "; configure DHCP antes do Hotspot.") }
:if ([:len [/ip hotspot profile find where name=$hsProfile]] = 0) do={ :error ("Perfil Hotspot nao encontrado: " . $hsProfile) }
:if ([:len [/ip hotspot find where interface=$hsInterface]] > 0) do={ :error ("Ja existe servidor Hotspot nesta interface; revise antes de continuar.") }
:if ([:len [/ip hotspot find where name=$hsName]] > 0) do={ :error ("Ja existe servidor com nome " . $hsName) }

/ip hotspot add name=$hsName interface=$hsInterface address-pool=none profile=$hsProfile disabled=no
:put ("Hotspot criado em " . $hsInterface . " com perfil " . $hsProfile . ".")
:put "Teste primeiro com notebook conectado por cabo a LAN; nao conecte o AP ainda."
