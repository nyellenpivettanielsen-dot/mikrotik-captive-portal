# Cria estrutura persistente na NAND e copia os arquivos Hotspot originais.
# Se existir diretório flash/, tudo fica dentro dele para sobreviver a reboot.
# Não apaga nem sobrescreve a pasta hotspot original.
# Execute depois do backup e confira /file print detail.

:local appRoot "hotspot-pix"
:if ([:len [/file find where name="flash"]] > 0) do={ :set appRoot "flash/hotspot-pix" }

:if ([:len [/file find where name=$appRoot]] = 0) do={
    /file add name=$appRoot type=directory
}
:foreach sub in={"rootfs";"data";"certs"} do={
    :local path ($appRoot . "/" . $sub)
    :if ([:len [/file find where name=$path]] = 0) do={
        /file add name=$path type=directory
    }
}
:local portalDir ($appRoot . "/portal")
:if ([:len [/file find where name=$portalDir]] = 0) do={
    :if ([:len [/file find where name="hotspot"]] > 0) do={
        /file copy "hotspot" name=$portalDir
    } else={
        /file add name=$portalDir type=directory
    }
}
:put ("Diretorios persistentes preparados em " . $appRoot)
:put ("Portal original copiado para " . $portalDir . "; envie os arquivos do projeto por WinBox sem apagar as demais paginas.")
:put ("Root-dir do Container: " . $appRoot . "/rootfs")
:put ("Mounts: " . $appRoot . "/data e " . $appRoot . "/certs")
