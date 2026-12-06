# Segurança e configuração do serviço local

Este guia descreve os parâmetros do protótipo. Não executar os comandos de ativação no roteador antes do preflight, backup, confirmação de espaço e revisão da topologia.

## Variáveis obrigatórias do container

- `MP_ACCESS_TOKEN`: token privado Mercado Pago. Usar credencial de teste durante homologação.
- `DATA_ENCRYPTION_KEY`: chave aleatória de 32 bytes codificada em Base64. Gerar fora do roteador com `openssl rand -base64 32`; guardar cópia offline segura. Perder essa chave impede descriptografar as senhas guardadas.
- `PORTAL_ORIGIN`: origem HTTPS exata que serve o login; não usar wildcard.
- `TLS_CERT_FILE` / `TLS_KEY_FILE`: certificado e chave privada usados pela API local; obrigatórios.
- `ROUTEROS_REST_URL`: URL HTTPS do RouterOS, incluindo `/rest`, com hostname/IP presente no certificado.
- `ROUTEROS_USERNAME` e `ROUTEROS_PASSWORD`: conta REST dedicada, nunca o administrador principal.
- `ROUTEROS_CA_FILE`: caminho opcional para o certificado CA público que assinou o certificado HTTPS do RouterOS. Nunca desativar validação TLS.
- `HOTSPOT_PROFILE`: perfil de usuário Hotspot existente; padrão `plano-24h`.
- `DATA_FILE`: arquivo persistente dentro do volume `root-dir`; padrão `/var/lib/hotspot/orders.json`.
- `PRICE_CENTS`: padrão 1500; manter fixo no servidor, não aceitar preço do browser.

Segredos não podem ir em HTML, JavaScript, GitHub, URL, logs ou export público. Variáveis do container ficam visíveis a administradores do roteador; proteger Winbox e acesso administrativo.

## Troca de conta Mercado Pago

O painel administrativo ainda não foi implementado. Enquanto isso, trocar de conta exige atualizar MP_ACCESS_TOKEN no ambiente do container pelo acesso administrativo ao RouterOS e reiniciar o container. Não inserir o token em arquivos do portal, no GitHub ou em chats.

## Conta REST dedicada

A API REST autentica como um usuário RouterOS e aplica as políticas desse usuário. Para criar/alterar usuários Hotspot, o protótipo precisa de `read,write,api,rest-api`. A política `write` é ampla e não limita a conta somente ao menu Hotspot. Por isso:
- usar usuário exclusivo do serviço, sem grupo `full`;
- restringir o endereço do usuário ao IP fixo do container (/32);
- restringir `www-ssl available-from` ao IP do container;
- manter a porta HTTPS inacessível pela rede de clientes e WAN;
- habilitar somente HTTPS, certificado confiável e TLS 1.2;
- não fornecer a senha administrativa principal ao serviço.

Exemplo ilustrativo — substituir nomes, IPs e certificado após mapear a topologia; não executar literalmente:

```routeros
/user/group/add name=hotspot-pix policy=read,write,api,rest-api
/user/add name=hotspot-pix group=hotspot-pix address=CONTAINER_VETH_IP/32 password="GERAR-SEGREDO-LONGO-FORA-DO-GITHUB"
/ip/service/set www-ssl disabled=no certificate=ROUTER_CERT available-from=CONTAINER_VETH_IP/32
/ip/service/webserver/set rest-plain=no
```

A regra de firewall para permitir HTTPS do container ao próprio roteador deve ser posicionada antes da regra final de drop da cadeia input, com interface e IP de origem específicos. Não abrir 443 para a rede Hotspot inteira.

## HTTPS do portal e da API

O portal Hotspot deve usar um certificado confiável e o método HTTPS do Hotspot; o hostname do certificado precisa corresponder ao DNS do portal. A API local também serve HTTPS com TLS_CERT_FILE e TLS_KEY_FILE. O navegador deve acessar a API por URL https:// e o CORS deve usar a origem HTTPS exata. Não usar certificado autoassinado que os clientes não confiem, nem enviar senha por HTTP. A chave do certificado montada no container deve ficar protegida.

## Rede

O serviço deve estar em uma VETH/rede privada, sem endereço público. O RouterOS precisa permitir que o container alcance:
- o próprio RouterOS em HTTPS/REST;
- DNS configurado;
- `api.mercadopago.com` por HTTPS de saída.

Clientes Hotspot só devem alcançar a API local pela porta encaminhada especificamente para o container; não devem alcançar REST/Winbox/SSH do roteador. A URL final do serviço só será preenchida em `hotspot/pix-config.js` depois de validar HTTPS confiável do portal e da API, firewall, NAT, rota e CORS. Não enviar senha de cliente por HTTP.

## Cadastro e renovação

- O portal e a API precisam operar em HTTPS com certificado confiável antes de coletar senha. O nome do usuário é o telefone normalizado em dígitos.
- O CPF é validado e enviado ao Mercado Pago como identificação do pagador; não é persistido no JSON local.
- A senha escolhida no checkout é a senha usada no login Hotspot.
- A senha é cifrada com AES-256-GCM antes de persistir; o texto puro só existe em memória durante o processamento.
- Renovação exige o mesmo telefone e senha já registrados.
- Usuários preexistentes no RouterOS que não estejam no banco local são recusados para evitar sobrescrever contas sem autenticação; precisam de migração administrativa controlada.
- Uma cobrança pendente por telefone é permitida por vez.
- Após confirmação server-side, o serviço cria/atualiza o usuário no perfil configurado e define vencimento absoluto 24h adiante; renovações antecipadas somam 24h ao vencimento atual.
- Ao vencer, o serviço desabilita o usuário e remove sessões ativas.

## Limitações ainda abertas

- Painel administrativo de troca de conta Mercado Pago ainda não existe.
- O worker consulta periodicamente pagamentos aprovados para detectar estorno/rejeição e revogar o acesso quando o pagamento revertido for o último que sustentou a conta; a detecção não é instantânea e requer homologação.
- O JSON local é protótipo, não banco transacional; precisa de retenção, backup/restauração e teste de queda de energia.
- A chave AES e o JSON precisam ser copiados juntos em backup seguro.
- A execução e o estado ficarão na NAND interna conforme requisito, apesar de a MikroTik recomendar disco externo para volumes Container. A escrita JSON é sincronizada em disco e deve ser monitorada; não ativar sem medir espaço e aceitar o risco de desgaste.
- Não há suporte para múltiplas instâncias do serviço.
- Não ativar em produção até concluir os testes de aceitação e validar o E50UG real.
