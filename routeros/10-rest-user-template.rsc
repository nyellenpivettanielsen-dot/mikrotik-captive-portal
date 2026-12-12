# USUARIO REST DEDICADO — escopo funcional limitado pelo IP de origem.
# A política write do RouterOS é ampla; não é restrita apenas ao menu Hotspot.
# A proteção principal é o address /32, www-ssl available-from e firewall.
# Configure senha aleatória forte localmente, sem $, aspas ou espaços. Use EXATAMENTE o mesmo valor em ROUTEROS_PASSWORD no template 18. Apague a copia editada deste script apos executar.
# Certificado hotspot-pix-rest-tls e VETH 172.31.255.2 precisam existir antes.

:local restUser "hotspot-pix-service"
:local restGroup "hotspot-pix-rest"
:local restPassword "SUBSTITUA-POR-SENHA-ALEATORIA-FORTE"
:local restCertificate "hotspot-pix-rest-tls"

:if ($restPassword = "SUBSTITUA-POR-SENHA-ALEATORIA-FORTE") do={ :error "Defina senha forte localmente antes de executar." }
:if ([:len [/certificate find where name=$restCertificate]] = 0) do={ :error "Certificado REST nao encontrado." }
:if ([:len [/interface veth find where name="veth-pix"]] = 0) do={ :error "VETH veth-pix nao encontrada." }

:if ([:len [/user group find where name=$restGroup]] = 0) do={
    /user group add name=$restGroup policy=read,write,api,rest-api
} else={
    /user group set [/user group find where name=$restGroup] policy=read,write,api,rest-api
}

:if ([:len [/user find where name=$restUser]] = 0) do={
    /user add name=$restUser group=$restGroup address=172.31.255.2/32 password=$restPassword comment="Hotspot Pix local service"
} else={
    /user set [/user find where name=$restUser] group=$restGroup address=172.31.255.2/32 password=$restPassword comment="Hotspot Pix local service"
}

# HTTPS somente para o Container. REST por HTTP fica desligado.
/ip service set www-ssl certificate=$restCertificate available-from=172.31.255.2/32 tls-version=only-1.2 disabled=no
/ip service webserver set rest-plain=no webfig-secure=no index-secure=no graphs-secure=no
/ip service set www disabled=yes
/ip service set api disabled=yes
/ip service set api-ssl disabled=yes
/ip service set ftp disabled=yes
/ip service set telnet disabled=yes

:put "Usuario REST criado/atualizado e www-ssl restrito ao Container."
:put "WinBox permanece habilitado. Revise /ip service print detail e /user print detail."
