(function () {
  "use strict";
  var form = document.getElementById("pix-form");
  if (!form) return;
  var apiBase = String(window.HOTSPOT_PIX_API_BASE || "");
  while (apiBase.endsWith("/")) apiBase = apiBase.slice(0, -1);
  var submit = document.getElementById("pix-submit");
  var result = document.getElementById("pix-result");
  var qrWrap = document.getElementById("pix-qr-wrap");
  var qrImage = document.getElementById("pix-qr");
  var copyField = document.getElementById("pix-copy");
  var copyButton = document.getElementById("pix-copy-button");
  var activePaymentId = null;
  var polling = false;
  function message(text) { result.textContent = text; }
  function request(path, options) {
    return fetch(apiBase + path, options).then(function (response) {
      return response.json().catch(function () { return {}; }).then(function (body) {
        if (!response.ok) throw new Error(body.error || "Não foi possível comunicar com o serviço Pix.");
        return body;
      });
    });
  }
  if (apiBase) {
    submit.disabled = false;
    submit.textContent = "Gerar Pix de R$ 15,00";
    message("Informe seus dados para gerar a cobrança Pix.");
  }
  form.addEventListener("submit", function (event) {
    event.preventDefault();
    if (!apiBase || polling) return;
    var email = document.getElementById("pix-email").value.trim();
    var phone = document.getElementById("pix-phone").value.trim();
    submit.disabled = true;
    message("Gerando cobrança Pix…");
    request("/api/v1/payments", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: email, phone: phone })
    }).then(function (payment) {
      activePaymentId = payment.id;
      copyField.value = payment.qr_code || "";
      qrImage.src = payment.qr_code_base64 ? "data:image/png;base64," + payment.qr_code_base64 : "";
      qrImage.hidden = !payment.qr_code_base64;
      qrWrap.hidden = false;
      message("Pix gerado. Após pagar, aguarde a confirmação.");
      polling = true;
      pollStatus();
    }).catch(function (error) {
      message(error.message);
      submit.disabled = false;
    });
  });
  function pollStatus() {
    if (!activePaymentId) { polling = false; return; }
    request("/api/v1/payments/" + encodeURIComponent(activePaymentId), { method: "GET" })
      .then(function (payment) {
        if (payment.status === "approved") {
          message("Pagamento aprovado. A liberação automática ainda está em homologação; procure o administrador.");
          polling = false;
          return;
        }
        if (payment.status === "rejected" || payment.status === "expired" || payment.status === "refunded") {
          message("Pagamento com status: " + payment.status + ". Se necessário, solicite ajuda ao administrador.");
          polling = false;
          submit.disabled = false;
          return;
        }
        message("Aguardando confirmação do Pix…");
        window.setTimeout(pollStatus, 5000);
      })
      .catch(function (error) {
        message(error.message + " Tentaremos novamente.");
        window.setTimeout(pollStatus, 10000);
      });
  }
  copyButton.addEventListener("click", function () {
    if (!copyField.value) return;
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(copyField.value).then(function () {
        message("Código Pix copiado.");
      }).catch(function () {
        copyField.focus(); copyField.select();
        message("Selecione e copie o código Pix.");
      });
    } else {
      copyField.focus(); copyField.select();
      message("Selecione e copie o código Pix.");
    }
  });
}());
