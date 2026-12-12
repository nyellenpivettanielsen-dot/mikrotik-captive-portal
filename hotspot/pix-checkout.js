(function () {
  "use strict";
  var form = document.getElementById("pix-form");
  if (!form) return;
  var apiBase = String(window.HOTSPOT_PIX_API_BASE || "");
  while (apiBase.endsWith("/")) apiBase = apiBase.slice(0, -1);
  if (apiBase && apiBase.indexOf("https://") !== 0) apiBase = "";
  var submit = document.getElementById("pix-submit");
  var recoverForm = document.getElementById("pix-recover-form");
  var recoverSubmit = document.getElementById("pix-recover-submit");
  var activePhone = "";
  var activePassword = "";
  var result = document.getElementById("pix-result");
  var qrWrap = document.getElementById("pix-qr-wrap");
  var qrImage = document.getElementById("pix-qr");
  var copyField = document.getElementById("pix-copy");
  var copyButton = document.getElementById("pix-copy-button");
  var checkoutLink = document.getElementById("pix-checkout-link");
  var activePaymentId = null;
  var polling = false;
  var pollDeadline = 0;
  function message(text) { result.textContent = text; }
  function showCheckoutLink(payment) {
    if (!checkoutLink) return;
    if (payment.ticket_url && /^https:\/\//.test(payment.ticket_url)) {
      checkoutLink.href = payment.ticket_url;
      checkoutLink.hidden = false;
    } else {
      checkoutLink.removeAttribute("href");
      checkoutLink.hidden = true;
    }
  }
  function request(path, options) {
    return fetch(apiBase + path, options).then(function (response) {
      return response.json().catch(function () { return {}; }).then(function (body) {
        if (!response.ok) throw new Error(body.error || "Não foi possível comunicar com o serviço Pix.");
        return body;
      });
    });
  }
  if (apiBase) {
    request("/api/v1/config", { method: "GET" }).then(function (config) {
      if (!config.pix_enabled) {
        message("Pagamento ainda não disponível. O administrador precisa configurar um provedor no painel local.");
        return;
      }
      submit.disabled = false;
      submit.textContent = config.payment_provider === "infinitepay" ? "Gerar link de pagamento" : "Gerar Pix de R$ 15,00";
      var cpfField = document.getElementById("pix-cpf");
      var cpfLabel = document.getElementById("pix-cpf-label");
      if (cpfField) { cpfField.required = config.payment_provider !== "infinitepay"; cpfField.hidden = config.payment_provider === "infinitepay"; }
      if (cpfLabel) cpfLabel.hidden = config.payment_provider === "infinitepay";
      recoverSubmit.disabled = false;
      message("Informe seus dados para gerar a cobrança Pix ou recupere uma cobrança existente.");
    }).catch(function () {
      message("Serviço Pix indisponível no momento. Tente novamente mais tarde.");
    });
  }
  form.addEventListener("submit", function (event) {
    event.preventDefault();
    if (!apiBase || polling) return;
    var email = document.getElementById("pix-email").value.trim();
    var cpf = document.getElementById("pix-cpf").value.replace(/[^0-9]/g, "");
    var phone = document.getElementById("pix-phone").value.trim();
    var password = document.getElementById("pix-password").value;
    activePhone = phone;
    activePassword = password;
    submit.disabled = true;
    recoverSubmit.disabled = true;
    message("Gerando cobrança Pix…");
    request("/api/v1/payments", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: email, phone: phone, cpf: cpf, password: password })
    }).then(function (payment) {
      if (!payment.id) throw new Error("O serviço não retornou um identificador de cobrança.");
      activePaymentId = payment.id;
      showCheckoutLink(payment);
      pollDeadline = Date.now() + (10 * 60 * 1000);
      copyField.value = payment.qr_code || "";
      qrImage.src = payment.qr_code_base64 ? "data:image/png;base64," + payment.qr_code_base64 : "";
      qrImage.hidden = !payment.qr_code_base64;
      qrWrap.hidden = !payment.qr_code && !payment.qr_code_base64;
      message(payment.status === "creating" ? "Confirmando a criação da cobrança…" : (payment.ticket_url ? "Link de pagamento criado. Abra o checkout e conclua o pagamento." : "Pix gerado. Após pagar, aguarde a confirmação."));
      polling = true;
      pollStatus();
    }).catch(function (error) {
      message(error.message);
      submit.disabled = false;
      recoverSubmit.disabled = false;
    });
  });
  recoverForm.addEventListener("submit", function (event) {
    event.preventDefault();
    if (!apiBase || polling) return;
    activePhone = document.getElementById("pix-recover-phone").value.trim();
    activePassword = document.getElementById("pix-recover-password").value;
    recoverSubmit.disabled = true;
    submit.disabled = true;
    message("Consultando sua cobrança Pix…");
    request("/api/v1/payments/recover", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ phone: activePhone, password: activePassword })
    }).then(function (payment) {
      if (!payment.id) throw new Error("Não encontramos uma cobrança recuperável.");
      activePaymentId = payment.id;
      showCheckoutLink(payment);
      pollDeadline = Date.now() + (10 * 60 * 1000);
      copyField.value = payment.qr_code || "";
      qrImage.src = payment.qr_code_base64 ? "data:image/png;base64," + payment.qr_code_base64 : "";
      qrImage.hidden = !payment.qr_code_base64;
      qrWrap.hidden = !payment.qr_code && !payment.qr_code_base64;
      if (payment.status === "approved" && payment.provisioned) {
        document.getElementById("username").value = activePhone.replace(/[^0-9]/g, "");
        document.getElementById("password").value = activePassword;
        message("Pagamento já confirmado. Seu acesso está provisionado; entre com seu telefone e senha.");
        recoverSubmit.disabled = false;
        if (window.showTab) window.showTab("login-panel");
        return;
      }
      message(payment.status === "creating" ? "Localizamos a cobrança; confirmando no provedor…" : (payment.ticket_url ? "Cobrança recuperada. Abra o checkout para pagar." : "Cobrança recuperada. Após pagar, aguarde a confirmação."));
      polling = true;
      pollStatus();
    }).catch(function (error) {
      message(error.message);
      recoverSubmit.disabled = false;
      submit.disabled = false;
    });
  });
  function pollStatus() {
    if (!activePaymentId || !polling) { polling = false; return; }
    if (Date.now() >= pollDeadline) {
      message("A consulta automática foi pausada após 10 minutos. O pagamento pode ter sido concluído; confira o status com o administrador antes de pagar novamente.");
      polling = false;
      submit.disabled = false;
      recoverSubmit.disabled = false;
      return;
    }
    request("/api/v1/payments/" + encodeURIComponent(activePaymentId), { method: "GET" })
      .then(function (payment) {
        if (payment.ticket_url) showCheckoutLink(payment);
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
          document.getElementById("username").value = activePhone.replace(/[^0-9]/g, "");
          document.getElementById("password").value = activePassword;
          message("Pagamento confirmado e acesso provisionado. Entre com seu telefone e senha.");
          polling = false;
          submit.disabled = false;
          recoverSubmit.disabled = false;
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
          recoverSubmit.disabled = false;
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
