# Viabilidade do serviço local no E50UG

## Fatos oficiais

- Modelo E50UG / hEX Refresh.
- CPU EN7562CT, dois núcleos a 950 MHz.
- RAM 512 MB.
- NAND interna 128 MB.
- RouterOS v7.
- USB 2.0 tipo A.
- EN7562CT aceita somente imagens Container arm32v5.

Fontes oficiais: [manual hEX Refresh](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh) e [manual RouterOS Containers](https://manual.mikrotik.com/docs/containers/).

## Decisão de armazenamento

O requisito confirmado é manter root-dir, estado JSON, credenciais cifradas e certificados na NAND interna. USB será usado exclusivamente para backup.

A documentação MikroTik recomenda disco externo para volumes Container e orienta evitar o armazenamento interno. Portanto, a opção escolhida contraria a recomendação oficial. É tecnicamente possível apontar root-dir e mounts para diretórios locais, mas não há garantia de vida útil da NAND ou de que a instalação caiba após incluir o pacote Container e os arquivos extraídos.

O diagnóstico conhecido reportou 128 MB totais e cerca de 104,4 MB livres. Isso não basta para aprovar a instalação: medir novamente no momento da instalação e depois de extrair a imagem.

## Imagem do projeto

- Go sem dependências externas.
- Build estático `GOOS=linux GOARCH=arm GOARM=5 CGO_ENABLED=0`.
- Dockerfile usa `scratch`, sem shell nem package manager.
- O painel HTML é embutido no binário.
- O build CI anterior produziu arquivo Docker ARMv5 de cerca de 2,6 MB e binário estático de cerca de 6 MB. O root-dir extraído e o pacote RouterOS ainda precisam ser medidos no aparelho.

## Regra de segurança

Não habilitar Container se:
- o pacote não for exatamente compatível com RouterOS instalado;
- a extração e o volume de dados deixarem pouca margem para atualizações e operação normal;
- o prefixo persistente da NAND não estiver confirmado;
- não existir backup criptografado e procedimento de recuperação.

Não migrar silenciosamente root-dir ou dados de execução para USB. Se a NAND não comportar a implantação com margem segura, parar e renegociar a restrição.

## Confirmação física

Container é desabilitado por padrão. É necessário instalar o pacote correspondente, ativar device-mode e confirmar fisicamente conforme o RouterOS solicitar. A documentação também alerta para os riscos de segurança de executar imagens de terceiros.

## Fontes

- [E50UG / hEX Refresh](https://help.mikrotik.com/docs/spaces/UM/pages/279052324/hEX+refresh)
- [RouterOS Containers](https://manual.mikrotik.com/docs/containers/)
