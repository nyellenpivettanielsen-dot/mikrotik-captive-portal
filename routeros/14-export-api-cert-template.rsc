# EXPORTA o certificado publico para o Container e reinicia somente quando mudar.
# Salvar este arquivo no MikroTik como hotspot-pix/refresh-api-cert.rsc.
# Ajuste certDir se a NAND persistente estiver dentro de flash/.
# Container deve ter name=hotspot-pix-service e mount de certDir em /certs.

:global lastPixFingerprint
:local certName "hotspot-pix-public"
:local certDir "hotspot-pix/certs"
:local containerName "hotspot-pix-service"
:local certIDs [/certificate find where name=$certName]
:if ([:len $certIDs] = 0) do={ :error "Certificado publico nao encontrado." }
:local certID [:pick $certIDs 0]
:local fingerprint [/certificate get $certID fingerprint]
:if ([:len $fingerprint] = 0) do={ :error "Fingerprint vazio; ACME ainda nao emitiu certificado." }
:if ($lastPixFingerprint != $fingerprint) do={
    :foreach f in=[/file find where name=($certDir . "/api.crt")] do={ /file remove $f }
    :foreach f in=[/file find where name=($certDir . "/api.key")] do={ /file remove $f }
    /certificate export-certificate $certName file-name=($certDir . "/api")
    :delay 3s
    :local cids [/container find where name=$containerName]
    :if ([:len $cids] = 0) do={ :error "Container hotspot-pix-service nao encontrado." }
    :local cid [:pick $cids 0]
    :do { /container stop $cid } on-error={}
    :delay 2s
    /container start $cid
    :set lastPixFingerprint $fingerprint
    :put "Certificado API exportado e Container reiniciado."
} else={
    :put "Certificado sem alteracao; nenhum restart necessario."
}
