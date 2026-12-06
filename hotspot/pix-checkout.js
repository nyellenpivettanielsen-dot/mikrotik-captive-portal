(function () {
  "use strict";
  var form = document.getElementById("pix-form");
  if (!form) return;
  var apiBase = String(window.HOTSPOT_PIX_API_BASE || "");
  while (apiBase.endsWith("/")) apiBase = apiBase.slice(0, -1);
  if (apiBase && apiBase.indexOf("https://") !== 0) apiBase = "";
  var submit = document.getElementById("pix-submit");
  var result = document.getElementById("pix-result");
  var qrWrap = document.getElementById("pix-qr-wrap");
  var qrImage = document.getElementById("pix-qr");
  var copyField = document.getElementById("pix-copy");
  var copyButton = document.getElementById("pix-copy-button");
  var activePaymentId = null;
  var polling = false;
  var pollDeadline = 0;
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
    var cpf = document.getElementById("pix-cpf").value.replace(/[^0-9]/g, "");
    var phone = document.getElementById("pix-phone").value.trim();
    var password = document.getElementById("pix-password").value;
    submit.disabled = true;
    message("Gerando cobrança Pix…");
    request("/api/v1/payments", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: email, phone: phone, cpf: cpf, password: password })
    }).then(function (payment) {
      if (!payment.id) throw new Error("O serviço não retornou um identificador de cobrança.");
      activePaymentId = payment.id;
      pollDeadline = Date.now() + (10 * 60 * 1000);
      copyField.value = payment.qr_code || "";
      qrImage.src = payment.qr_code_base64 ? "data:image/png;base64," + payment.qr_code_base64 : "";
      qrImage.hidden = !payment.qr_code_base64;
      qrWrap.hidden = !payment.qr_code && !payment.qr_code_base64;
      message(payment.status === "creating" ? "Confirmando a criação da cobrança Pix…" : "Pix gerado. Após pagar, aguarde a confirmação.");
      polling = true;
      pollStatus();
    }).catch(function (error) {
      message(error.message);
      submit.disabled = false;
    });
  });
  function pollStatus() {
    if (!activePaymentId || !polling) { polling = false; return; }
    if (Date.now() >= pollDeadline) {
      message("A consulta automática foi pausada após 10 minutos. O pagamento pode ter sido concluído; confira o status com o administrador antes de pagar novamente.");
      polling = false;
      submit.disabled = false;
      return;
    }
    request("/api/v1/payments/" + encodeURIComponent(activePaymentId), { method: "GET" })
      .then(function (payment) {
        if (payment.qr_code || payment.qr_code_base64) {
          copyField.value = payment.qr_code || "";
          qrImage.src = payment.qr_code_base64 ? "data:image/png;base64," + payment.qr_code_base64 : "";
          qrImage.hidden = !payment.qr_code_base64;
          qrWrap.hidden = false;
        }
        if (payment.status === "creating") {
          message("Confirmando a criação da cobrança Pix…");
          window.setTimeout(pollStatus, 5000);
          return;
        }
        if (payment.status === "approved" && payment.provisioned) {
          document.getElementById("username").value = document.getElementById("pix-phone").value.replace(/[^0-9]/g, "");
          document.getElementById("password").value = document.getElementById("pix-password").value;
          message("Pagamento confirmado e acesso provisionado. Entre com seu telefone e senha.");
          polling = false;
          if (window.showTab) window.showTab("login-panel");
          return;
        }
        if (payment.status === "approved" && !payment.provisioned) {
          message("Pagamento aprovado. Estamos configurando seu acesso…");
          window.setTimeout(pollStatus, 5000);
          return;
        }
        if (payment.status === "rejected" || payment.status === "expired" || payment.status === "refunded" || payment.status === "creation_failed") {
          qrWrap.hidden = true;
          message(payment.status === "creation_failed" ? "Não foi possível confirmar a criação desta cobrança. Você pode tentar novamente; se houve débito, procure o administrador antes de pagar de novo." : "Pagamento com status: " + payment.status + ". Se necessário, solicite ajuda ao administrador.");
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
