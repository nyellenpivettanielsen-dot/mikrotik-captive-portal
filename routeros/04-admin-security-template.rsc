# SEGURANCA — procedimento manual; não cole sem revisar.
# 1) Crie o administrador substituto com senha NOVA e exclusiva:
# /user add name=novo-admin group=full password="DIGITE-UMA-SENHA-FORTE-AQUI"
# 2) Abra uma SEGUNDA sessão Winbox com novo-admin e confirme que funciona.
# 3) Só depois desative o admin padrão:
# /user disable [find where name="admin"]
# Não reutilize credenciais compartilhadas em conversas. Não salve senha neste arquivo.
# RouterOS não oferece permissão REST limitada apenas a /ip/hotspot/user.
# Não exponha REST, API, Winbox ou SSH à rede pública do Hotspot.
# Se REST for indispensável, use HTTPS com certificado válido e firewall restrito à LAN/VPN administrativa.
