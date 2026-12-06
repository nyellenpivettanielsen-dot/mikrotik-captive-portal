# CRIA mounts, envlist e Container local para RouterOS 7.20.8.
# IMPORTANTE: 7.20 usa mounts= e /container/mounts add name=...; nao use mountlists= (7.21+).
# Tudo fica na NAND; USB e apenas backup.
# Nao incluir MP_ACCESS_TOKEN: configure a conta pelo painel HTTPS /admin depois de iniciar.
# Preencha todos os placeholders localmente. ROUTEROS_PASSWORD deve ser idêntica a restPassword no template 10. Apague a copia editada deste script apos executar. Nunca commitar valores reais.

:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }
:local rootDir ($appRoot . "/rootfs")
:local dataDir ($appRoot . "/data")
:local certDir ($appRoot . "/certs")
:local tarFile ($appRoot . "/hotspot-pix-armv5.tar")
:local envList "HOTSPOT_PIX_ENV"
:local dataMount "HOTSPOT_PIX_DATA"
:local certMount "HOTSPOT_PIX_CERTS"
:local containerName "hotspot-pix-service"

# Substitua estes valores localmente antes de executar.
:local portalOrigin "https://NOME-DNS-IP-CLOUD.sn.mynetname.net"
:local encryptionKey "BASE64_DE_32_BYTES_ALEATORIOS"
:local adminPassword "SUBSTITUA_POR_SENHA_ADMIN_FORTE"
:local adminCIDRs "IP_ADMINISTRATIVO/32"
:local routerPassword "SUBSTITUA_POR_SENHA_REST_FORTE"

:if ($portalOrigin = "https://NOME-DNS-IP-CLOUD.sn.mynetname.net") do={ :error "Defina PORTAL_ORIGIN com o dns-name real do IP Cloud." }
:if ($encryptionKey = "BASE64_DE_32_BYTES_ALEATORIOS") do={ :error "Defina DATA_ENCRYPTION_KEY com 32 bytes aleatorios em Base64." }
:if ($adminPassword = "SUBSTITUA_POR_SENHA_ADMIN_FORTE") do={ :error "Defina ADMIN_PASSWORD localmente." }
:if ($adminCIDRs = "IP_ADMINISTRATIVO/32") do={ :error "Defina ADMIN_ALLOWED_CIDRS com o IP real de gestao." }
:if ($routerPassword = "SUBSTITUA_POR_SENHA_REST_FORTE") do={ :error "Defina a senha do usuario REST." }

:if ([:len [/file find where name=$rootDir]] = 0) do={ :error ("root-dir nao encontrado: " . $rootDir . "; execute script 16.") }
:if ([:len [/file find where name=$dataDir]] = 0) do={ :error ("Diretorio data nao encontrado: " . $dataDir) }
:if ([:len [/file find where name=$certDir]] = 0) do={ :error ("Diretorio certs nao encontrado: " . $certDir) }
:if ([:len [/file find where name=$tarFile]] = 0) do={ :error ("TAR ARMv5 nao encontrado: " . $tarFile) }
:if ([:len [/file find where name=($certDir . "/api.crt")]] = 0) do={ :error "Certificado publico api.crt nao encontrado; execute script 14." }
:if ([:len [/file find where name=($certDir . "/api.key")]] = 0) do={ :error "Chave TLS api.key nao encontrada; execute script 14." }
:if ([:len [/file find where name=($certDir . "/router-ca.crt")]] = 0) do={ :error "CA REST router-ca.crt nao encontrada; execute script 09." }
:if ([:len [/interface veth find where name="veth-pix"]] = 0) do={ :error "VETH veth-pix nao encontrada; execute template 08." }
:if ([:len [/user find where name="hotspot-pix-service"]] = 0) do={ :error "Usuario REST hotspot-pix-service nao encontrado; execute template 10." }
:if ([:len [/ip hotspot user profile find where name="plano-24h"]] = 0) do={ :error "Perfil plano-24h nao encontrado; execute template 01." }
:if ([:len [/container find where name=$containerName]] > 0) do={ :error "Container ja existe; nao execute novamente." }
:if ([:len [/container envs find where list=$envList]] > 0) do={ :error "Env list ja existe; revise antes de executar." }

# Persistencia: diretórios NAND do RouterOS montados dentro do Container.
/container mounts add name=$dataMount src=$dataDir dst=/var/lib/hotspot
/container mounts add name=$certMount src=$certDir dst=/certs

# Segredos e configuração. MP_ACCESS_TOKEN é inserido depois no painel /admin.
/container envs add list=$envList key=PORTAL_ORIGIN value=$portalOrigin
/container envs add list=$envList key=DATA_ENCRYPTION_KEY value=$encryptionKey
/container envs add list=$envList key=ADMIN_PASSWORD value=$adminPassword
/container envs add list=$envList key=ADMIN_ALLOWED_CIDRS value=$adminCIDRs
/container envs add list=$envList key=ROUTEROS_REST_URL value="https://172.31.255.1/rest"
/container envs add list=$envList key=ROUTEROS_USERNAME value="hotspot-pix-service"
/container envs add list=$envList key=ROUTEROS_PASSWORD value=$routerPassword
/container envs add list=$envList key=ROUTEROS_CA_FILE value="/certs/router-ca.crt"
/container envs add list=$envList key=TLS_CERT_FILE value="/certs/api.crt"
/container envs add list=$envList key=TLS_KEY_FILE value="/certs/api.key"
/container envs add list=$envList key=DATA_FILE value="/var/lib/hotspot/state.json"
/container envs add list=$envList key=LISTEN_ADDR value=":8443"
/container envs add list=$envList key=HOTSPOT_PROFILE value="plano-24h"
/container envs add list=$envList key=PRICE_CENTS value="1500"

# RouterOS 7.20.8 usa mounts= e envlists=.
/container add file=$tarFile interface=veth-pix root-dir=$rootDir mounts=($dataMount . "," . $certMount) envlists=$envList dns=1.1.1.1,1.0.0.1 name=$containerName start-on-boot=yes auto-restart-interval=10s

:put "Container importado. Aguarde status=stopped e depois execute /container start hotspot-pix-service."
:put "Depois confira /container print detail e acesse https://<dns-name-ip-cloud>:8443/admin a partir do IP administrativo."
:put "Configure o Access Token Mercado Pago no painel /admin; ele sera cifrado no state.json."
