# Agenda exportacao diaria do certificado quando o IP Cloud/ACME renovar.
# Requer device-mode scheduler=yes e o arquivo refresh-api-cert.rsc salvo no NAND.
# O primeiro ciclo executa no startup; depois verifica uma vez por dia.

:local schedulerName "hotspot-pix-cert-refresh"
:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }
:local scriptPath ($appRoot . "/refresh-api-cert.rsc")
:if ([:len [/file find where name=$scriptPath]] = 0) do={ :error ("Arquivo de refresh nao encontrado: " . $scriptPath) }
:if ([:len [/system scheduler find where name=$schedulerName]] > 0) do={ :error "Scheduler ja existe; revise antes de executar novamente." }
/system scheduler add name=$schedulerName start-time=startup interval=1d on-event=("/import file-name=" . $scriptPath) policy=read,write,policy,test,sensitive
:put "Scheduler diario criado para exportar certificado apenas quando fingerprint mudar."
