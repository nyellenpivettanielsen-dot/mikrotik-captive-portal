# Configura Trial no perfil Hotspot existente, preservando os métodos de login atuais.
# Antes de executar, substitua default pelo nome confirmado em /ip hotspot profile print.
# Acrescenta somente o método trial ao login-by atual; preserva os demais métodos.

:local hsProfile "default"
:local pids [/ip hotspot profile find where name=$hsProfile]
:if ([:len $pids] = 0) do={ :error ("Perfil Hotspot nao encontrado: " . $hsProfile) }
:local pid [:pick $pids 0]
/ip hotspot profile set $pid trial-uptime-limit=10m trial-uptime-reset=1d
:local loginBy [/ip hotspot profile get $pid login-by]
:if ([:find $loginBy "trial"] = nil) do={
    :if ([:len $loginBy] = 0) do={
        /ip hotspot profile set $pid login-by=trial
    } else={
        /ip hotspot profile set $pid login-by=($loginBy . ",trial")
    }
}
:put ("Trial configurado em " . $hsProfile . ": 10m; reset 1d.")
:put ("Metodos de login preservados e Trial habilitado: " . [/ip hotspot profile get $pid login-by])
:put "O Trial nativo inicia ao clicar no link de Trial, nao quando o cliente solicita um Pix."
