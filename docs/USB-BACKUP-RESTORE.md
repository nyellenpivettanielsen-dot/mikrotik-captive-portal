# Backup e restauração pelo USB

## O que o backup contém

O template routeros/06-usb-backup-template.rsc salva no pen drive:
- backup binário criptografado do RouterOS (inclui configuração, device-mode, Container, envlists e certificados no RouterOS);
- rootfs do Container;
- data/state.json;
- certs (certificado público da API, chave privada TLS e CA pública REST);
- portal Hotspot do projeto e cópia da pasta Hotspot original;
- script refresh-api-cert.rsc;
- login.html raiz, se existir.

O USB contém arquivos sensíveis. Guarde-o fisicamente protegido. O backup binário é protegido por senha; os diretórios copiados são arquivos comuns, então não compartilhe o USB nem o deixe conectado permanentemente.

## Antes de fazer backup

**Backup inicial antes da instalação:** antes de executar os templates, faça pelo WinBox/Terminal `/system backup save name=baseline password=<senha-forte>` e copie o arquivo `.backup` para o USB. O template 06 só funciona depois de criar appRoot/rootfs, data, certs e portal com o template 16.

1. Confirmar o nome real do disco em /disk print e /file print.
2. Confirmar o prefixo persistente (flash/ ou raiz).
3. Editar no template o nome do USB, o rótulo e uma senha forte de backup.
4. Executar manualmente e conferir se todos os diretórios foram copiados.
5. Apagar do RouterOS as cópias editadas dos templates 06, 10 e 18 após execução, pois podem conter senhas. Guardar a DATA_ENCRYPTION_KEY e senhas de recuperação em local seguro separado. O backup binário contém envlists criptografados pelo backup; sem a senha de backup não restaura.

## Restauração — mesmo E50UG

1. Desconectar o roteador Wi-Fi e manter um computador ligado por cabo ao MikroTik.
2. Conectar o USB e confirmar que a pasta de backup existe e contém router-config.backup, rootfs/, data/, certs/ e portal/.
3. No WinBox, abrir Files e confirmar que o backup binário e os diretórios são legíveis.
4. Restaurar o backup binário pelo WinBox (System → Backup → Load), informando a senha. O equipamento reinicia e a configuração volta ao estado do backup.
5. Reconectar pelo WinBox e confirmar /system device-mode print, pacote Container, VETH, bridge, IPs e Hotspot.
6. Copiar do USB para o caminho persistente appRoot os diretórios rootfs, data, certs e portal, além de refresh-api-cert.rsc. Preserve os nomes e não sobrescreva arquivos sem confirmar.
7. Confirmar que envlists contém DATA_ENCRYPTION_KEY, ADMIN_PASSWORD, ADMIN_ALLOWED_CIDRS e ROUTEROS_PASSWORD corretos. Nunca gerar uma nova DATA_ENCRYPTION_KEY para um state.json antigo.
8. Confirmar certificado IP Cloud/ACME válido; se necessário executar script 14 para exportar a chave/certificado e reiniciar Container.
9. Confirmar que o scheduler hotspot-pix-cert-refresh existe e aponta para o arquivo correto.
10. Conferir /container print detail; se estiver stopped, iniciar com /container start hotspot-pix-service.
11. Testar /healthz, /admin, login Hotspot, status de usuários e consulta de pagamento antes de liberar clientes.

## Restauração em outro roteador

Não carregar backup binário de um E50UG em outro modelo/dispositivo sem procedimento de migração validado. Certificados, identidade, endereços, interface lists, MAC binding, VETH, DHCP e WAN podem divergir. Use somente a restauração de arquivos após reconfigurar a topologia e emitir novo certificado.

## Limitações

- Este procedimento ainda precisa ser testado com um USB real e uma restauração de laboratório.
- O backup de diretórios contém chave privada TLS e dados pessoais; proteja o USB.
- A DATA_ENCRYPTION_KEY é indispensável para decifrar senhas e tokens do state.json.
- Não desligar o roteador imediatamente após uma transação; RouterOS pode atrasar gravações na NAND.
