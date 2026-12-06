# CERTIFICADO PUBLICO AUTOMATICO via MikroTik IP Cloud + Let's Encrypt DNS-01.
# Nao exige dominio comprado nem porta 80 aberta para o desafio sn.mynetname.net.
# Requer internet funcional no RouterOS e horario NTP correto.
# A mesma DNS name sera usada no Hotspot e na API local :8443.

:local certName "hotspot-pix-public"

/ip cloud set ddns-enabled=yes update-time=yes
:delay 10s
:local dnsName [/ip cloud get dns-name]
:if ([:len $dnsName] = 0) do={ :error "IP Cloud ainda nao forneceu dns-name; confira /ip cloud print." }
:if ([:len [/certificate find where name=$certName]] > 0) do={ :error "Certificado hotspot-pix-public ja existe; confira status antes de criar outro." }

/certificate add-acme name=$certName directory-url=https://acme-v02.api.letsencrypt.org/directory domain-names=$dnsName
:delay 10s
:put ("DNS name IP Cloud: " . $dnsName)
:put "Confira /certificate print detail e aguarde acme-status=valid."
:put "O certificado renova automaticamente no RouterOS."
