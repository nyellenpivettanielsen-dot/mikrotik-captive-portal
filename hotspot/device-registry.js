(function () {
  "use strict";
  var form = document.getElementById("device-list-form");
  if (!form) return;
  var result = document.getElementById("device-result");
  var list = document.getElementById("device-list");
  var api = String(window.HOTSPOT_PIX_API_BASE || "").replace(/\/+$/, "");
  function credentials() {
    return {
      phone: document.getElementById("device-phone").value.replace(/[^0-9]/g, ""),
      password: document.getElementById("device-password").value
    };
  }
  function request(method, body) {
    return fetch(api + "/api/v1/devices" + (method === "POST" ? "/list" : ""), {
      method: method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    }).then(function (response) {
      return response.json().catch(function () { return {}; }).then(function (data) {
        if (!response.ok) throw new Error(data.error || "Não foi possível consultar os aparelhos.");
        return data;
      });
    });
  }
  function render(data) {
    list.textContent = "";
    data.devices.forEach(function (device) {
      var card = document.createElement("div");
      card.className = "notice";
      var title = document.createElement("p");
      title.textContent = device.name + " — " + device.mac;
      var rename = document.createElement("button");
      rename.type = "button";
      rename.className = "submit";
      rename.textContent = "Alterar nome";
      rename.addEventListener("click", function () {
        var name = window.prompt("Nome deste aparelho:", device.name);
        if (!name || !name.trim()) return;
        var body = credentials();
        body.mac = device.mac;
        body.name = name.trim();
        request("PATCH", body).then(render).catch(showError);
      });
      var remove = document.createElement("button");
      remove.type = "button";
      remove.className = "submit";
      remove.textContent = "Remover aparelho";
      remove.addEventListener("click", function () {
        if (!window.confirm("Remover este aparelho da conta?")) return;
        var body = credentials();
        body.mac = device.mac;
        request("DELETE", body).then(render).catch(showError);
      });
      card.appendChild(title);
      card.appendChild(rename);
      card.appendChild(remove);
      list.appendChild(card);
    });
    result.textContent = "Aparelhos cadastrados: " + data.used + " de " + data.limit + ".";
  }
  function showError(error) { result.textContent = error.message; }
  form.addEventListener("submit", function (event) {
    event.preventDefault();
    result.textContent = "Consultando…";
    request("POST", credentials()).then(render).catch(showError);
  });
}());