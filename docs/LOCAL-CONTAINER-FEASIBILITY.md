# Viabilidade do serviço local no E50UG

## Fatos oficiais do equipamento
- Modelo: E50UG / hEX Refresh.
- CPU: EN7562CT, dois núcleos a 950 MHz.
- RAM: 512 MB.
- Armazenamento interno: 128 MB NAND.
- RouterOS: v7.
- USB físico: presente no hardware, mas este projeto não assume seu uso.

Fontes: manual hEX Refresh e especificações oficiais MikroTik, links ao final.

## Compatibilidade de containers
A documentação RouterOS lista o pacote `container` para ARM/ARM64/x86, mas especifica uma restrição especial: dispositivos com CPU EN7562CT, como o hEX Refresh, aceitam somente imagens `arm32v5`. Isso reduz significativamente o conjunto de imagens disponíveis. O protótipo usa Go sem dependências externas e compila para `GOARCH=arm GOARM=5 CGO_ENABLED=0`.

## Limite de armazenamento
A MikroTik recomenda disco externo com desempenho adequado para containers e desaconselha volumes de container no armazenamento interno. O requisito confirmado é manter serviço, root-dir, estado JSON e certificados na NAND; USB será usado exclusivamente para backup. Isso contraria a recomendação oficial de usar disco externo e evitar volumes na NAND. A viabilidade depende do espaço real após instalar o pacote e extrair a imagem, e do desgaste de escrita. Não presumir que cabe ou que é seguro gravar na NAND.

## Tamanho do protótipo medido no CI
A compilação cruzada gerou binário ARM EABI5 estático de aproximadamente 6 MB; o arquivo Docker ARMv5 ficou em aproximadamente 2,6 MB no runner. Isso não inclui pacote Container, root-dir extraído, banco e certificados no roteador. O espaço NAND livre real ainda precisa ser medido.

## Plano de validação sem risco
1. Fazer backup/export e recolher o diagnóstico somente leitura em `routeros/00-preflight.rsc`.
2. Conferir versão RouterOS, arquitetura reportada, pacotes instalados, espaço NAND livre e memória.
3. Compilar a imagem ARMv5 fora do roteador e medir o tamanho.
4. Não habilitar `container=yes` nem enviar imagem ao roteador antes de confirmar espaço e recuperação.
5. Se não houver espaço seguro ou a versão não oferecer o pacote, interromper a opção A sem alterar a configuração.

## Ativação física
A funcionalidade Container é desabilitada por padrão e requer instalação do pacote correspondente, alteração de device-mode e confirmação física por botão/reset ou ciclo de energia conforme instrução apresentada pelo RouterOS. Essa etapa não pode ser feita pelo GitHub e não deve ser tentada sem backup e acesso físico.

## Segurança
A MikroTik alerta que imagens de terceiros ampliam a superfície de ataque e que containers executam código com riscos relevantes. Usar apenas imagem mínima construída e auditada pelo projeto, sem shell, sem gerenciador de pacotes, sem portas WAN e com rede isolada. O protótipo atual roda como root dentro do container para gravar no volume; isso é um risco adicional e deve ser considerado na decisão de instalação.

## Decisão provisória
A opção A é tecnicamente explorável como protótipo ARMv5 com root-dir na NAND, mas contraria a recomendação da MikroTik e não está aprovada para produção. O primeiro bloqueio é medir o pacote Container, extração e margem NAND no aparelho. Se não houver espaço seguro, interromper; não transferir silenciosamente os dados de execução para USB.

## Fontes oficiais
- [hEX Refresh / E50UG](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)
- [RouterOS Containers](https://manual.mikrotik.com/docs/containers/)
- [RouterOS packages](https://help.mikrotik.com/docs/spaces/ROS/pages/40992872/Packages)
