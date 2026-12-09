const API_URL = "/orders";
const statusLabels = { pending: "Pendente", in_progress: "Em andamento", delivered: "Entregue", cancelled: "Cancelado" };
const paymentLabels = { pending: "Pendente", paid: "Pago", refunded: "Reembolsado" };
const methodLabels = { cash: "Dinheiro", card: "Cartão", online: "Online" };
let allOrders = [];
const el = id => document.getElementById(id);
const elements = {
  orders: el("orders"), total: el("total"), pending: el("pending"),
  inProgress: el("in-progress"), delivered: el("delivered"), cancelled: el("cancelled"),
  unpaid: el("unpaid"), form: el("order-form"), message: el("message"), submit: el("create-order-button")
};
async function request(url, options = {}) {
  const response = await fetch(url, { headers: { "Content-Type": "application/json" }, ...options });
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error || "Ocorreu um erro na comunicação com o servidor.");
  return data;
}
function money(cents) {
  return new Intl.NumberFormat("pt-IE", { style: "currency", currency: "EUR" }).format((cents || 0) / 100);
}
function renderOrders(orders) {
  elements.total.textContent = orders.length;
  elements.pending.textContent = orders.filter(o => o.status === "pending").length;
  elements.inProgress.textContent = orders.filter(o => o.status === "in_progress").length;
  elements.delivered.textContent = orders.filter(o => o.status === "delivered").length;
  elements.cancelled.textContent = orders.filter(o => o.status === "cancelled").length;
  elements.unpaid.textContent = orders.filter(o => o.payment_status === "pending").length;
  elements.orders.replaceChildren();
  if (!orders.length) {
    const empty = document.createElement("p"); empty.className = "empty"; empty.textContent = "Não foram encontrados pedidos.";
    elements.orders.appendChild(empty); return;
  }
  orders.forEach(order => {
    const card = document.createElement("article"); card.className = "order-card";
    const top = document.createElement("div"); top.className = "order-top";
    const title = document.createElement("strong"); title.textContent = `Pedido #${order.id}`;
    const badge = document.createElement("span"); badge.className = `status ${order.status}`; badge.textContent = statusLabels[order.status] || order.status;
    top.append(title, badge);
    const details = [
      `Cliente: ${order.customer}`, `Endereço: ${order.address}`,
      `Entregador: ${order.delivery_person || "Não atribuído"}`,
      `Valor: ${money(order.amount_cents)}`,
      `Pagamento: ${paymentLabels[order.payment_status] || "Pendente"} · ${methodLabels[order.payment_method] || "Dinheiro"}`
    ];
    details.forEach(text => { const p = document.createElement("p"); p.textContent = text; card.appendChild(p); });
    const controls = document.createElement("div"); controls.className = "card-controls";
    const statusSelect = document.createElement("select"); statusSelect.setAttribute("aria-label", `Estado do pedido ${order.id}`);
    Object.entries(statusLabels).forEach(([value, label]) => { const option = document.createElement("option"); option.value = value; option.textContent = label; option.selected = value === order.status; statusSelect.appendChild(option); });
    statusSelect.addEventListener("change", () => updateOrder(order.id, { status: statusSelect.value }, statusSelect));
    const paymentSelect = document.createElement("select"); paymentSelect.setAttribute("aria-label", `Pagamento do pedido ${order.id}`);
    Object.entries(paymentLabels).forEach(([value, label]) => { const option = document.createElement("option"); option.value = value; option.textContent = `Pagamento: ${label}`; option.selected = value === (order.payment_status || "pending"); paymentSelect.appendChild(option); });
    paymentSelect.addEventListener("change", () => updatePayment(order.id, paymentSelect.value, paymentSelect));
    controls.append(statusSelect, paymentSelect); card.append(top, controls); elements.orders.appendChild(card);
  });
}
function applySearch() {
  const term = el("search").value.trim().toLocaleLowerCase("pt-IE");
  const filtered = allOrders.filter(o => [o.customer, o.address, o.delivery_person].join(" ").toLocaleLowerCase("pt-IE").includes(term));
  renderOrders(filtered);
}
async function loadOrders() {
  try { allOrders = await request(API_URL); applySearch(); }
  catch (error) { elements.orders.textContent = error.message; }
}
async function updateOrder(id, changes, control) {
  control.disabled = true;
  try { await request(`${API_URL}/${id}`, { method: "PATCH", body: JSON.stringify(changes) }); await loadOrders(); }
  catch (error) { alert(error.message); await loadOrders(); }
  finally { control.disabled = false; }
}
async function updatePayment(id, paymentStatus, control) {
  control.disabled = true;
  try { await request(`${API_URL}/${id}/payment`, { method: "PATCH", body: JSON.stringify({ payment_status: paymentStatus }) }); await loadOrders(); }
  catch (error) { alert(error.message); await loadOrders(); }
  finally { control.disabled = false; }
}
elements.form.addEventListener("submit", async event => {
  event.preventDefault();
  const customer = el("customer").value.trim(), address = el("address").value.trim();
  const amount = Number(el("amount").value || 0);
  if (!customer || !address) { elements.message.textContent = "Preencha o nome do cliente e o endereço."; return; }
  if (!Number.isFinite(amount) || amount < 0) { elements.message.textContent = "Informe um valor válido."; return; }
  const payload = {
    customer, address, delivery_person: el("delivery-person").value.trim(),
    amount_cents: Math.round(amount * 100), payment_method: el("payment-method").value,
    payment_status: el("payment-status").value
  };
  elements.submit.disabled = true; elements.submit.textContent = "A guardar..."; elements.message.textContent = "";
  try { await request(API_URL, { method: "POST", body: JSON.stringify(payload) }); elements.form.reset(); elements.message.textContent = "Pedido criado com sucesso."; await loadOrders(); }
  catch (error) { elements.message.textContent = error.message; }
  finally { elements.submit.disabled = false; elements.submit.textContent = "Criar pedido"; }
});
el("refresh-button").addEventListener("click", loadOrders);
el("search").addEventListener("input", applySearch);
loadOrders();
