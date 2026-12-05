import { getOrderStatusLabel, getOrderStatusModifier } from "../components/order-card.js";
import { BasePage } from "../core/base-page.js";
import { orderService, paymentPage } from "../services/order-service.js";
import { escapeHTML, formatCurrency, isOrderID, shortID } from "../shared/format.js";

const view = new BasePage({ pageName: "orders", requireAuth: true });
const $ = (selector) => document.querySelector(selector);
const root = $("[data-payment-root]");
const action = $("[data-payment-action]");
const refresh = $("[data-payment-refresh]");
const badge = $("[data-payment-badge]");
const params = new URLSearchParams(location.search);
const id = params.get("order_id");
const messages = {
  "Payment processing will be retried": "Обработка платежа возобновится автоматически.",
  "Payment result requires reconciliation before another attempt": "Статус платежа требует проверки магазином.",
  "Products are no longer available": "Товары больше не доступны в нужном количестве."
};
let order;
let busy = false;

function confirmationLink(raw) {
  try {
    const url = new URL(raw);
    if (!url.username && !url.password && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1"].includes(url.hostname)))) return url.href;
  } catch { /* The provider may not have returned a confirmation URL yet. */ }
  return null;
}
function render() {
  if (!order) return;
  const status = order.status;
  const paid = status === "paid";
  const canceled = status === "canceled";
  root.classList.remove("payment-result--pending", "payment-result--success", "payment-result--fail");
  root.classList.add(paid ? "payment-result--success" : canceled ? "payment-result--fail" : "payment-result--pending");
  $("[data-payment-title]").textContent = paid ? "Оплата подтверждена" : canceled ? "Заказ отменён" : "Оплата заказа";
  $("[data-payment-message]").textContent = paid ? "Платёж подтверждён магазином." : canceled ? "Платёж не завершился. Можно оформить новую покупку в каталоге." : "Статус обновится, когда магазин получит результат от платёжного сервиса.";
  badge.className = `payment-result__badge order-card__status${getOrderStatusModifier(status)}`;
  badge.textContent = getOrderStatusLabel(status);
  const meta = $("[data-payment-meta]");
  meta.innerHTML = `<div class="payment-result__meta-row"><dt>Заказ</dt><dd>#${escapeHTML(shortID(order.id))}</dd></div><div class="payment-result__meta-row"><dt>Сумма</dt><dd>${formatCurrency(order.total_minor)}</dd></div>`;
  meta.hidden = false;
  action.hidden = paid || canceled || order.payment_message === "Payment result requires reconciliation before another attempt";
  action.disabled = busy;
  action.textContent = status === "processing_payment" ? "Продолжить оплату" : "Перейти к оплате";
  refresh.disabled = busy;
  $("[data-payment-primary]").href = `./orders.html?order_id=${encodeURIComponent(id)}`;
  view.setStatus(messages[order.payment_message] || getOrderStatusLabel(status));
}
async function update({ start = false, follow = false } = {}) {
  if (busy) return;
  busy = true;
  action.disabled = refresh.disabled = true;
  try {
    order = start ? await orderService.startPayment(id) : await orderService.getOrder(id);
    render();
    for (let attempt = 0; attempt < 8; attempt++) {
      const url = confirmationLink(order.confirmation_url);
      if (order.status !== "processing_payment") return;
      if (follow && url) {
        location.assign(url);
        return;
      }
      await new Promise((resolve) => setTimeout(resolve, 1500));
      order = await orderService.getOrder(id);
      render();
    }
    if (order.status === "processing_payment" && !order.payment_message) {
      view.setStatus("Обработка ещё идёт. Можно обновить статус или открыть заказ позже.");
    }
  } catch (error) {
    view.showError(error);
  } finally {
    busy = false;
    action.disabled = refresh.disabled = false;
  }
}
if (await view.mount()) {
  if (!isOrderID(id)) {
    $("[data-payment-title]").textContent = "Выберите заказ";
    $("[data-payment-message]").textContent = "Откройте нужный заказ в истории, чтобы увидеть его статус.";
    badge.hidden = refresh.hidden = true;
    view.setStatus("История заказов доступна в личном кабинете.");
  } else {
    action.addEventListener("click", () => void update({ start: true, follow: true }));
    refresh.addEventListener("click", () => void update());
    const start = params.get("start") === "1";
    if (start) history.replaceState(null, "", paymentPage(id));
    await update({ start, follow: start });
  }
}
