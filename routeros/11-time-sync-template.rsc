# HORA E NTP — importante para vencimento absoluto de 24 horas e logs.
# Executar somente depois de a WAN e o DNS do MikroTik funcionarem.
# Define fuso local e habilita sincronização NTP; não altera WAN/firewall.

:local ntp1 "time.cloudflare.com"
:local ntp2 "time.google.com"

/system clock set time-zone-name=America/Sao_Paulo
:if ([:len [/system ntp client servers find where address=$ntp1]] = 0) do={
    /system ntp client servers add address=$ntp1
}
:if ([:len [/system ntp client servers find where address=$ntp2]] = 0) do={
    /system ntp client servers add address=$ntp2
}
/system ntp client set enabled=yes
:put "NTP habilitado. Aguarde sincronizacao e confira /system ntp client print e /system clock print."
