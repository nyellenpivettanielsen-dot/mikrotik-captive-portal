# ErnestoNet — 10 minutos de janela temporária para pagamento por aparelho.
# RouterOS registra o uso do trial por MAC e permite reutilizar somente após trial-uptime reset.
# 3650d equivale a aproximadamente 10 anos: na prática, uma única janela temporária para pagamento por MAC.
# Ajuste o nome do Server Profile abaixo ao perfil real do seu Hotspot.

:local serverProfile "default"
:local trialProfile "ernestonet-trial-10m"
:local serverID [/ip hotspot profile find where name=$serverProfile]
:if ([:len $serverID] = 0) do={
    :error ("Server Profile nao encontrado: " . $serverProfile)
}

:if ([:len [/ip hotspot user profile find where name=$trialProfile]] = 0) do={
    /ip hotspot user profile add name=$trialProfile shared-users=1 session-timeout=10m add-mac-cookie=no comment="ErnestoNet - janela de pagamento 10 minutos"
} else={
    /ip hotspot user profile set [/ip hotspot user profile find where name=$trialProfile] shared-users=1 session-timeout=10m rate-limit="" add-mac-cookie=no comment="ErnestoNet - janela de pagamento 10 minutos"
}

/ip hotspot profile set $serverID login-by=http-chap,https,cookie,trial trial-uptime=10m/3650d trial-user-profile=$trialProfile

:put "Janela de pagamento ErnestoNet configurada: 10 minutos por MAC, reset em 3650 dias."
:put "O portal login.html mostra o botao somente quando o RouterOS indicar que o MAC ainda pode usar o trial."
