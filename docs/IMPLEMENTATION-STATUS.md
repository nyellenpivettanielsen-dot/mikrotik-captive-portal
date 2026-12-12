# Estado de implementação

## Requisitos definidos

- MikroTik E50UG / RouterOS 7.20.8 Long-term no diagnóstico.
- Portal, backend, dados e certificados no próprio MikroTik; sem VPS ou banco de aplicação externo.
- NAND interna para Container/root-dir e mounts; USB exclusivamente para backup.
- R$ 15,00 por 24 horas corridas.
- Até 3 dispositivos permanentes por conta, identificados por MAC observado pelo RouterOS; até 3 sessões simultâneas por conta.
- Sem limite de banda imposto pelo perfil do projeto.
- Sem teste gratuito; o plano pago é obrigatório para provisionar a conta Hotspot.
- Cadastro/login por telefone e senha; renovação com a mesma identidade.
- Mercado Pago Pix; primeiro token configurado pelo painel local /admin.

## Desenvolvido no GitHub

- Portal Hotspot em português, login CHAP por HTTPS, checkout Pix e recuperação de cobrança com telefone/senha.
- Serviço Go compilado para linux/arm/v5 e imagem Docker scratch.
- Criação de cobrança de R$ 15,00, QR/copia e cola, idempotência e consulta server-side com validação de valor/moeda/referência.
- Recuperação de criação após falha de rede e recuperação da cobrança após refresh.
- Access Token Mercado Pago configurado em /admin, validado e cifrado em state.json; não fica no portal nem no envlist.
- Painel /admin com HTTPS, Basic Auth, allowlist CIDR, rate limit e troca de conta/token.
- Senhas Hotspot e tokens por cobrança cifrados com AES-256-GCM.
- Ledger de créditos de 24h usando timestamp real de aprovação; renovação soma ao vencimento atual.
- Reconciliação periódica de reembolso/chargeback e reversão do crédito correspondente.
- Provisionamento, renovação, desativação e desconexão via RouterOS REST HTTPS.
- Perfil de três sessões simultâneas, sem rate-limit; método Trial não habilitado.
- Registro de até três MACs por conta com data de primeiro/último acesso, hostname DHCP quando fornecido, nome padrão quando ausente e renomeação/remoção pelo cliente.
- Registro automático após login Hotspot: backend valida usuário + IP + MAC na tabela de sessões ativas do RouterOS; quarto MAC é desconectado e a remoção de um aparelho libera vaga.
- Interface ErnestoNet e aba “Meus aparelhos”; testes unitários de normalização MAC, limite 3, persistência e observação da sessão RouterOS.
- Recuperação de pagamento protegida por senha, rate limit por IP e telefone.
- JSON atômico com fsync, rename e rollback em memória quando a persistência falha.
- Preflight somente leitura ampliado para interfaces, bridge, DHCP, rotas, DNS, firewall, serviços e Hotspot.
- Templates RouterOS 00–20 para diagnóstico, Hotspot, segurança, backup USB, device-mode, VETH/NAT, REST TLS, NTP, IP Cloud ACME, HTTPS, diretórios, Container e start.
- Backup binário criptografado + cópia de rootfs/data/certs/portal para USB; procedimento de restauração documentado.
- CI valida sintaxe JS (incluindo painel embutido), gofmt, testes Go com race detector, go vet, cross-build ARMv5 e TAR Docker.

## Ainda depende do aparelho e da rede real

- Instalar o pacote container-7.20.8-arm.npk e confirmar device-mode fisicamente.
- Medir espaço NAND após pacote e extração; o diagnóstico anterior encontrou cerca de 104,4 MB livres.
- Confirmar diretório flash/ persistente, portas WAN/LAN, DHCP/PPPoE/VLAN/MAC binding do provedor, bridge e interface list WAN.
- Emitir certificado IP Cloud/ACME, exportar e testar renovação/scheduler.
- Configurar IP administrativo estável e ADMIN_ALLOWED_CIDRS.
- Testar backup e restauração com o USB físico.
- Homologar Pix, renovação, 3 sessões e 3 MACs persistentes, ausência de Trial, chargeback, reboot, NTP e perda de energia no E50UG.
- Confirmar no Hotspot real que /ip/hotspot/active retorna MAC/endereço e que o IP visto pelo container corresponde ao IP real do cliente.
- Confirmar DNS/certificado/CORS da API local e que appRoot/portal/alogin.html é efetivamente selecionado pelo perfil Hotspot.

## Limite

O CI verifica o código e a imagem, não o hardware físico. A instalação na NAND contraria a recomendação MikroTik de usar disco externo para volumes Container e precisa ser interrompida se não houver margem livre segura. Não aceitar pagamentos reais até todos os testes físicos e de aceitação passarem.
