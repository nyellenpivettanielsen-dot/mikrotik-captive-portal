# Walled Garden: hosts Mercado Pago solicitados.
# Tráfego originado no roteador não depende do Walled Garden do Hotspot.
# O Trial concede acesso normal durante 10 minutos; regras abaixo são contingência.

:if ([:len [/ip hotspot walled-garden find where dst-host="mercadopago.com"]] = 0) do={ /ip hotspot walled-garden add dst-host="mercadopago.com" action=allow comment="Hotspot Pix - MP apex" }
:if ([:len [/ip hotspot walled-garden find where dst-host="*.mercadopago.com"]] = 0) do={ /ip hotspot walled-garden add dst-host="*.mercadopago.com" action=allow comment="Hotspot Pix - MP subdomains" }
:if ([:len [/ip hotspot walled-garden find where dst-host="mercadopago.com.br"]] = 0) do={ /ip hotspot walled-garden add dst-host="mercadopago.com.br" action=allow comment="Hotspot Pix - MP BR apex" }
:if ([:len [/ip hotspot walled-garden find where dst-host="*.mercadopago.com.br"]] = 0) do={ /ip hotspot walled-garden add dst-host="*.mercadopago.com.br" action=allow comment="Hotspot Pix - MP BR subdomains" }
:put "Regras Walled Garden adicionadas. Revise necessidade e escopo antes de produção."
