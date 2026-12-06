# ATIVACAO CONTROLADA — NAO EXECUTAR ANTES DE BACKUP E REVISAO.
# O preflight anterior mostrou device-mode=home, que desabilita Hotspot, Container e Scheduler.
# Esta alteração requer confirmação física em até 5 minutos:
# pressionar RESET/MODE conforme o RouterOS solicitar OU desligar/ligar a energia.
# Reboot normal não confirma e cancela a alteração.
# O comando altera somente os recursos indicados, preservando o modo home e outros flags.

:put "Estado atual do device-mode:"
/system device-mode print
:put "Solicitando Hotspot, Container e Scheduler. Confirme fisicamente quando solicitado."
/system device-mode update hotspot=yes container=yes scheduler=yes
:put "Depois da confirmação e reboot, confira /system device-mode print."
