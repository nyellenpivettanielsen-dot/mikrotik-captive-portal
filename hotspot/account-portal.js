(function(){
"use strict";
var api=String(window.HOTSPOT_PIX_API_BASE||"").replace(/\/+$/,"");
var current={name:"",phone:"",password:"",email:"",data:null};
var countdownTimer=null;
function el(id){return document.getElementById(id);}
function showTab(id){document.querySelectorAll(".tab").forEach(function(b){b.setAttribute("aria-selected",b.dataset.target===id?"true":"false");});document.querySelectorAll(".panel").forEach(function(p){p.classList.toggle("active",p.id===id);});}
document.querySelectorAll(".tab").forEach(function(b){b.addEventListener("click",function(){showTab(b.dataset.target);});});
function request(path,body,method){return fetch(api+path,{method:method||"POST",headers:{"Content-Type":"application/json"},body:body?JSON.stringify(body):undefined,cache:"no-store"}).then(function(r){return r.json().catch(function(){return {};}).then(function(data){if(!r.ok)throw new Error(data.error||"Não foi possível concluir a operação.");return data;});});}
function fmtDate(value){if(!value||value==="0001-01-01T00:00:00Z")return "Sem vencimento";var d=new Date(value);return isNaN(d.getTime())?"—":d.toLocaleString("pt-BR");}
function timeLeft(seconds){seconds=Math.max(0,Number(seconds)||0);var days=Math.floor(seconds/86400),hours=Math.floor((seconds%86400)/3600),minutes=Math.floor((seconds%3600)/60);if(days)return days+"d "+hours+"h restantes";if(hours)return hours+"h "+minutes+"min restantes";return minutes+" min restantes";}
function startCountdown(data){
if(countdownTimer)window.clearInterval(countdownTimer);
var expiry=new Date(data.expires_at||"").getTime();
if(!isFinite(expiry)||expiry<=0)return;
function tick(){var seconds=Math.max(0,Math.floor((expiry-Date.now())/1000));el("account-time").textContent=data.status==="active"?timeLeft(seconds):"Acesso indisponível";if(seconds===0&&data.status==="active"){data.status="expired";current.data.status="expired";el("account-status").textContent="Plano vencido — renove para voltar a navegar";el("connect-button").hidden=true;}}
tick();countdownTimer=window.setInterval(tick,1000);
}
function renderDashboard(data){
current.data=data;current.name=data.name||"";el("account-dashboard").hidden=false;startCountdown(data);el("account-result").textContent="Conta carregada.";
el("account-name").textContent=data.name||"Nome não informado";el("account-phone").textContent=data.phone;el("account-email").textContent=data.email||"Não informado";
var labels={active:"Plano ativo — internet liberada",expired:"Plano vencido — renove para voltar a navegar",blocked:"Acesso bloqueado pelo administrador",no_plan:"Cadastro criado — ainda não há um plano pago"};
el("account-status").textContent=labels[data.status]||data.status;
el("account-time").textContent=data.status==="active"?timeLeft(data.remaining_seconds):data.status==="no_plan"?"Sem plano ativo":"Acesso indisponível";
el("account-expiry").textContent=data.expires_at&&data.expires_at!=="0001-01-01T00:00:00Z"?"Vence em "+fmtDate(data.expires_at):"Compre um plano para ativar sua internet.";
el("connect-button").hidden=data.status!=="active";
var list=el("account-devices");list.textContent="";
(data.devices||[]).forEach(function(d){
var card=document.createElement("div");card.className="device";
var name=document.createElement("strong");name.textContent=d.name;
var mac=document.createElement("div");mac.className="muted";mac.textContent=d.mac;
var rename=document.createElement("button");rename.type="button";rename.textContent="Renomear";
rename.addEventListener("click",function(){var next=window.prompt("Nome para este aparelho:",d.name);if(!next||!next.trim())return;request("/api/v1/devices",{phone:current.phone,password:current.password,mac:d.mac,name:next.trim()},"PATCH").then(refreshDashboard).catch(function(e){window.alert(e.message);});});
var remove=document.createElement("button");remove.type="button";remove.textContent="Remover";
remove.addEventListener("click",function(){if(!window.confirm("Remover "+d.name+" da sua conta?"))return;request("/api/v1/devices",{phone:current.phone,password:current.password,mac:d.mac},"DELETE").then(refreshDashboard).catch(function(e){window.alert(e.message);});});
card.appendChild(name);card.appendChild(mac);card.appendChild(rename);card.appendChild(remove);list.appendChild(card);
});
if(!(data.devices||[]).length){var empty=document.createElement("p");empty.className="muted";empty.textContent="Nenhum aparelho registrado ainda. O aparelho será cadastrado ao conectar com um plano ativo.";list.appendChild(empty);}
}
function refreshDashboard(){return request("/api/v1/accounts/dashboard",{phone:current.phone,password:current.password}).then(renderDashboard);}
window.accountPortalLogin=function(event){
if(event)event.preventDefault();
var phone=el("username").value.replace(/[^0-9]/g,""),password=el("password").value;
el("account-login").disabled=true;el("account-result").textContent="Verificando seus dados…";
current.phone=phone;current.password=password;
request("/api/v1/accounts/dashboard",{phone:phone,password:password}).then(function(data){current.email=data.email||"";renderDashboard(data);}).catch(function(e){el("account-result").textContent=e.message;el("account-result").className="notice error";el("account-dashboard").hidden=true;}).finally(function(){el("account-login").disabled=false;});
return false;
};
window.connectHotspot=function(){if(!current.data||current.data.status!=="active")return;el("username").value=current.phone;el("password").value=current.password;if(typeof window.doLogin==="function"){window.doLogin();}else{document.login.submit();}};
el("connect-button").addEventListener("click",window.connectHotspot);
el("renew-button").addEventListener("click",function(){el("pix-phone").value=current.phone;el("pix-email").value=current.email;el("pix-password").value=current.password;showTab("pix-panel");});
el("account-logout").addEventListener("click",function(){if(countdownTimer)window.clearInterval(countdownTimer);current={name:"",phone:"",password:"",email:"",data:null};el("account-dashboard").hidden=true;el("account-result").textContent="Você saiu da sua conta.";el("username").value="";el("password").value="";});
var paymentReturnParams=new URLSearchParams(window.location.search);
var paymentReturnOrder=paymentReturnParams.get("order_nsu");
var paymentReturnSlug=paymentReturnParams.get("slug")||paymentReturnParams.get("invoice_slug");
var paymentReturnTransaction=paymentReturnParams.get("transaction_nsu");
if(paymentReturnOrder&&paymentReturnSlug&&paymentReturnTransaction){
el("account-result").textContent="Confirmando seu pagamento diretamente com a InfinitePay…";
request("/api/v1/payments/infinitepay/confirm",{order_nsu:paymentReturnOrder,invoice_slug:paymentReturnSlug,transaction_nsu:paymentReturnTransaction}).then(function(payment){
el("account-result").className="notice success";
el("account-result").textContent=payment.status==="approved"&&payment.provisioned?"Pagamento confirmado! Entre com seu telefone e senha para conectar à internet.":"Retorno recebido. O sistema ainda está confirmando o pagamento.";
showTab("login-panel");
}).catch(function(){
el("account-result").className="notice error";
el("account-result").textContent="Não foi possível confirmar automaticamente. Entre na sua conta e aguarde a atualização do pagamento.";
});
}
el("register-form").addEventListener("submit",function(event){event.preventDefault();var payload={name:el("register-name").value,phone:el("register-phone").value,email:el("register-email").value,password:el("register-password").value};var button=this.querySelector("button");button.disabled=true;el("register-result").textContent="Criando seu cadastro…";request("/api/v1/accounts/register",payload).then(function(data){el("register-result").className="notice success";el("register-result").textContent="Cadastro criado! Agora entre com seu telefone e senha para acessar seu painel e comprar um plano.";el("username").value=data.phone;el("password").value="";el("register-password").value="";showTab("login-panel");}).catch(function(e){el("register-result").className="notice error";el("register-result").textContent=e.message;}).finally(function(){button.disabled=false;});});
}());