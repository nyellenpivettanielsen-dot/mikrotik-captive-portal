# Walled Garden do ErnestoNet.
# O backend consulta Mercado Pago/InfinitePay server-side; os clientes não recebem acesso geral após a janela.
# O checkout hospedado InfinitePay precisa continuar acessível caso a janela de 10 minutos termine
# enquanto o comprador conclui o pagamento. Libere somente o domínio do provedor de checkout.

:if ([:len [/ip hotspot walled-garden find where dst-host="*.infinitepay.io"]] = 0) do={
    /ip hotspot walled-garden add action=accept dst-host="*.infinitepay.io" comment="ErnestoNet: InfinitePay hosted checkout"
}
:if ([:len [/ip hotspot walled-garden find where dst-host="infinitepay.io"]] = 0) do={
    /ip hotspot walled-garden add action=accept dst-host="infinitepay.io" comment="ErnestoNet: InfinitePay checkout root domain"
}

:put "Walled Garden configurado apenas para o checkout hospedado InfinitePay."
:put "A API local :8443 é liberada pelo template 08 no IP LAN do MikroTik."
:put "Nao libere dominios genericos de navegacao nem dominios de bancos."
