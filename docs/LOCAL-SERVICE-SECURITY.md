# Segurança do serviço local

Este serviço roda no próprio E50UG. Não há backend externo. O state.json, root-dir e certificados ficam na NAND interna por requisito; USB é somente backup. A decisão contraria a recomendação MikroTik de usar disco externo para volumes Container, então a margem NAND precisa ser medida. O RouterOS pode manter gravações em cache por até cerca de 40 segundos; perda abrupta de energia nesse intervalo pode corromper o state.json ou certificados.

## Segredos

- Access Token Mercado Pago somente no backend. Na primeira inicialização é fornecido por variável; depois é cifrado e persistido no state.json.
- Cada cobrança guarda cópia cifrada do token e ID da conta que a criou. Se o token novo for da mesma conta, pedidos em reconciliação recebem a nova credencial atomicamente; se for outra conta, os pedidos antigos continuam com o token anterior. Não revogar o token antigo enquanto houver cobranças ou reconciliação pendente.
- Senhas Hotspot são cifradas com AES-256-GCM.
- `DATA_ENCRYPTION_KEY` deve ser 32 bytes aleatórios em Base64. Faça cópia segura junto do backup; sem ela não é possível abrir os dados cifrados.
- Não inserir token, senha, CPF ou dados de clientes no GitHub, HTML, JavaScript, URL ou logs.

## Painel administrativo Mercado Pago

O painel local está em `/admin`:
- HTTPS obrigatório;
- Basic Auth com usuário configurável `ADMIN_USERNAME` (conta mestre `ernestomasterbo`) e senha `ADMIN_PASSWORD` (mínimo 11 caracteres, derivada com PBKDF2-HMAC-SHA256 e salt aleatório);
- allowlist `ADMIN_ALLOWED_CIDRS`, limitada a IP/CIDR de gestão;
- rate limit;
- validação do token no endpoint `/users/me` antes de salvar;
- token salvo cifrado, nunca retornado ao navegador.

Nunca incluir a rede inteira dos clientes na allowlist. Preferir uma porta ou sub-rede física de administração separada.

Templates locais: routeros/09-rest-certificate-template.rsc cria CA/certificado para o IP interno da VETH; routeros/10-rest-user-template.rsc cria o usuário dedicado e desliga REST HTTP, WebFig e serviços FTP/Telnet/API não usados. Não executar antes de confirmar a VETH.

## REST RouterOS

A conta REST dedicada requer `read,write,api,rest-api`; a permissão `write` é ampla e não limita a conta somente a Hotspot. Por isso:
- não usar grupo `full` nem a conta principal;
- restringir origem ao IP /32 do Container;
- habilitar somente `www-ssl` com certificado confiável;
- restringir `www-ssl available-from` e firewall ao Container;
- não expor REST, Winbox, SSH ou API à WAN ou à rede Hotspot;
- validar certificado TLS sempre.

## Portal e API

O portal e a API usam o hostname IP Cloud do próprio MikroTik e certificado público Let's Encrypt obtido via ACME DNS-01 no RouterOS. Com DNS name e SSL certificate válidos, o Hotspot anuncia a URL do portal por DHCP; https-redirect=no evita interceptar HTTPS de sites externos. O login.html injeta $(hostname) na URL da API; a origem CORS é PORTAL_ORIGIN=https://<dns-name>. O portal permite cadastro sem plano, login da conta, consulta do dashboard e criação/recuperação do PIX antes de autenticar o Hotspot. O navegador envia a senha somente por HTTPS e o backend valida cada operação; a senha fica em memória da página enquanto o cliente está logado e não é salva em localStorage. O certificado público é exportado para o Container e renovado via scheduler. A CA interna separada continua protegendo RouterOS REST.

A API deve ser acessível aos clientes apenas na porta encaminhada para o Container, inclusive antes da autenticação Hotspot para permitir cadastro e pagamento. O Walled Garden libera somente o IP local do MikroTik na porta TCP/8443; a VETH não deve ser exposta diretamente à WAN. O Mercado Pago continua sendo acessado pelo Container, não pelo cliente.

## Cobrança, renovação e reversão

Cada pagamento aprovado adiciona um crédito de 24 horas ao ledger da conta. Uma renovação soma 24 horas ao prazo existente; se já venceu, o novo crédito começa na aprovação. Quando o Mercado Pago informa reembolso/chargeback, o crédito daquele pagamento é revertido e a validade é recalculada a partir dos demais créditos não revertidos. A reconciliação é periódica, portanto não instantânea.

## Persistência

O JSON é gravado em arquivo temporário, sincronizado e renomeado atomicamente. Isso reduz risco de arquivo parcialmente gravado, mas não oferece transações entre vários arquivos nem substitui backup. O backup deve incluir:
- backup binário RouterOS criptografado;
- state.json;
- certificados e chave privada TLS;
- cópia segura da DATA_ENCRYPTION_KEY;
- senha de recuperação do backup.

O script `routeros/06-usb-backup-template.rsc` é manual e precisa ser adaptado ao nome do disco e caminho NAND vistos no aparelho.

## Riscos e validações restantes

- Container roda como root dentro do ambiente Linux.
- NAND interna é usada apesar da recomendação MikroTik por armazenamento externo.
- Compatibilidade do pacote Container, espaço após extração e desgaste precisam ser medidos.
- Domínio/certificados, VETH, firewall, allowlist de administração e backup/restore precisam ser homologados no E50UG físico.
- Testar com credenciais Mercado Pago de teste antes de qualquer cobrança real.
