# BACKUP MANUAL — USB apenas para cópia de segurança.
# NÃO agendar antes de testar manualmente a gravação e restauração.
# Ajuste diskName, appRoot, backupLabel e digite uma senha forte localmente.
# Nunca commitar senha real nem enviar este script preenchido ao GitHub.
#
# Antes: /disk print
# Confirme também o caminho persistente do NAND em /file print detail.
# Requer política sensitive para gerar backup binário.

:local diskName "usb1"
:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }
:local backupLabel "backup-AAAA-MM-DD"
:local backupPassword "SUBSTITUA-POR-SENHA-FORTE-LOCAL"

:if ($backupLabel = "backup-AAAA-MM-DD") do={ :error "Edite backupLabel com a data de hoje antes de executar." }
:if ($backupPassword = "SUBSTITUA-POR-SENHA-FORTE-LOCAL") do={ :error "Defina uma senha forte localmente antes de executar." }
:if ([:len [/disk find where name=$diskName]] = 0) do={ :error ("USB nao encontrado: " . $diskName) }
:if ([:len [/file find where name=($appRoot . "/data")]] = 0) do={ :error "Diretorio de dados do servico nao encontrado; confira appRoot." }
:if ([:len [/file find where name=($appRoot . "/certs")]] = 0) do={ :error "Diretorio de certificados nao encontrado; confira appRoot." }

:local backupDir ($diskName . "/hotspot-pix-" . $backupLabel)
:if ([:len [/file find where name=$backupDir]] > 0) do={ :error ("Pasta de backup ja existe: " . $backupDir . ". Escolha outro backupLabel.") }
/file add name=$backupDir type=directory

# Backup binário criptografado da configuração RouterOS.
# É específico deste aparelho; mantenha a senha separada.
/system backup save name=($backupDir . "/router-config") password=$backupPassword

# Copia recursivamente o estado JSON e os certificados/chaves.
# A pasta certs contém a chave privada TLS: proteja fisicamente o USB.
/file copy ($appRoot . "/rootfs") name=($backupDir . "/rootfs")
/file copy ($appRoot . "/data") name=($backupDir . "/data")
/file copy ($appRoot . "/certs") name=($backupDir . "/certs")
/file copy ($appRoot . "/portal") name=($backupDir . "/portal")
:if ([:len [/file find where name=($appRoot . "/refresh-api-cert.rsc")]] > 0) do={
    /file copy ($appRoot . "/refresh-api-cert.rsc") name=($backupDir . "/refresh-api-cert.rsc")
}
/file copy "hotspot" name=($backupDir . "/hotspot")
:if ([:len [/file find where name="login.html"]] > 0) do={
    /file copy "login.html" name=($backupDir . "/login.html")
}
:if ([:len [/file find where name=($appRoot . "/payment-service-armv5.tar")]] > 0) do={
    /file copy ($appRoot . "/payment-service-armv5.tar") name=($backupDir . "/payment-service-armv5.tar")
}

:put ("Backup criado em " . $backupDir)
:put "Confirme os arquivos no WinBox > Files e teste a restauração em procedimento controlado."
:put "Guarde DATA_ENCRYPTION_KEY e a senha do backup em local seguro separado."
