# NAO liberar dominios Mercado Pago no Walled Garden.
# A chamada ao Mercado Pago é feita pelo Container no próprio MikroTik, não pelo cliente.
# O único destino que clientes não autenticados precisam acessar é a API local :8443,
# liberada de forma restrita pelo template routeros/08-container-network-template.rsc.
# Não adicione *.mercadopago.com.br ao Walled Garden: isso daria navegação externa antes do login.

:put "Nenhuma regra Mercado Pago necessária no Walled Garden."
:put "A API local é liberada pelo template 08 apenas no IP LAN do MikroTik e TCP/8443."
