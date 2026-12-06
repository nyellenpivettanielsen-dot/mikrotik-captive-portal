# Liga o certificado publico ao perfil Hotspot existente.\n# https-redirect=no evita erros de certificado ao cliente abrir sites HTTPS externos; o DHCP captive-portal option usa o hostname/certificado valido.
# O DNS name IP Cloud cria uma entrada DNS estatica local para o Hotspot.
# Confirme o nome do perfil e o certificado antes de executar.

:local hsProfile "hsprof1"
:local certName "hotspot-pix-public"
:local dnsName [/ip cloud get dns-name]
:local pids [/ip hotspot profile find where name=$hsProfile]
:if ([:len $pids] = 0) do={ :error ("Perfil Hotspot nao encontrado: " . $hsProfile) }
:if ([:len [/certificate find where name=$certName]] = 0) do={ :error "Certificado publico nao encontrado." }
:if ([:len $dnsName] = 0) do={ :error "IP Cloud dns-name vazio." }
:local pid [:pick $pids 0]
/ip hotspot profile set $pid dns-name=$dnsName ssl-certificate=$certName https-redirect=no
:local loginBy [/ip hotspot profile get $pid login-by]
:if ([:find $loginBy "https"] = nil) do={
    :if ([:len $loginBy] = 0) do={
        /ip hotspot profile set $pid login-by=https
    } else={
        /ip hotspot profile set $pid login-by=($loginBy . ",https")
    }
}
:put ("Hotspot usando HTTPS: " . $dnsName)
:put ("Metodos de login preservados: " . [/ip hotspot profile get $pid login-by])
