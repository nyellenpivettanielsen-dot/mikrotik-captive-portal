# EXPORTA o certificado publico para o Container e reinicia somente quando mudar.
# Salvar este arquivo no MikroTik como hotspot-pix/refresh-api-cert.rsc.
# Ajuste certDir se a NAND persistente estiver dentro de flash/.
# Container deve ter name=hotspot-pix-service e mount de certDir em /certs.
# A chave privada exportada fica sem senha na NAND para o Go carregar; proteja acesso e backup.

:global lastPixFingerprint
:local certName "hotspot-pix-public"
:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }
:local certDir ($appRoot . "/certs")
:local containerName "hotspot-pix-service"
:local certIDs [/certificate find where name=$certName]
:if ([:len $certIDs] = 0) do={ :error "Certificado publico nao encontrado." }
:local certID [:pick $certIDs 0]
:local fingerprint [/certificate get $certID fingerprint]
:if ([:len $fingerprint] = 0) do={ :error "Fingerprint vazio; ACME ainda nao emitiu certificado." }
:if ($lastPixFingerprint != $fingerprint) do={
    :foreach f in=[/file find where name=($certDir . "/api-next.crt")] do={ /file remove $f }
    :foreach f in=[/file find where name=($certDir . "/api-next.key")] do={ /file remove $f }
    /certificate export-certificate $certName file-name=($certDir . "/api-next")
    :delay 3s
    :local newCert [/file find where name=($certDir . "/api-next.crt")]
    :local newKey [/file find where name=($certDir . "/api-next.key")]
    :if ([:len $newCert] = 0 || [:len $newKey] = 0) do={ :error "Exportacao do certificado nao gerou CRT e KEY." }
    :foreach f in=[/file find where name=($certDir . "/api.crt")] do={ /file remove $f }
    :foreach f in=[/file find where name=($certDir . "/api.key")] do={ /file remove $f }
    /file set $newCert name=($certDir . "/api.crt")
    /file set $newKey name=($certDir . "/api.key")
    :local cids [/container find where name=$containerName]
    :if ([:len $cids] = 0) do={ :error "Container hotspot-pix-service nao encontrado." }
    :local cid [:pick $cids 0]
    :do { /container stop $cid } on-error={}
    :delay 3s
    /container start $cid
    :delay 5s
    :if ([/container get $cid status] != "running") do={ :error "Container nao iniciou; fingerprint nao foi atualizado e o scheduler tentara novamente." }
    :set lastPixFingerprint $fingerprint
    :put "Certificado API exportado e Container reiniciado."
} else={
    :put "Certificado sem alteracao; nenhum restart necessario."
}
