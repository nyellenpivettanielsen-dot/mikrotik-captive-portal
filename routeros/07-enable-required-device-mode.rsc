# ATIVACAO CONTROLADA — instale primeiro container-7.20.8-arm.npk e faça backup.
# NAO EXECUTAR antes de revisar o estado atual e o plano de recuperação.
# O preflight anterior mostrou device-mode=home, que desabilita Hotspot, Container e Scheduler.
# Esta alteração requer confirmação física conforme o prompt do RouterOS.
# Em RouterBOARD, normalmente é um toque breve no RESET; NAO segure o botão para não restaurar padrão de fábrica.
# O comando altera somente os recursos indicados, preservando o modo home e outros flags.

:put "Estado atual do device-mode:"
/system device-mode print
:put "Solicitando Hotspot, Container e Scheduler. Confirme fisicamente quando solicitado."
/system device-mode update hotspot=yes container=yes scheduler=yes
:put "Depois da confirmação e reboot, confira /system device-mode print."
