import { escapeHTML, formatCurrency, formatDate, shortID } from "../shared/format.js";
import { paymentPage } from "../services/order-service.js";

const labels = {
  paid: "Оплачен", canceled: "Отменён",
  pending_payment: "Ожидает оплаты", processing_payment: "Оплата обрабатывается"
};
const hints = {
  paid: "Магазин подтвердил оплату.", canceled: "Заказ отменён. Товары можно выбрать заново в каталоге.",
  pending_payment: "Откройте страницу оплаты, чтобы завершить покупку.",
  processing_payment: "Магазин проверяет состояние платежа."
};
export const getOrderStatusLabel = (status) => labels[status] || "Статус уточняется";
export function getOrderStatusModifier(status) {
  if (status === "paid") return " order-card__status--paid";
  if (status === "canceled") return " order-card__status--canceled";
  return " order-card__status--pending";
}
function badge(status) {
  return `<span class="order-card__status${getOrderStatusModifier(status)}">${getOrderStatusLabel(status)}</span>`;
}
export function createOrderCard(order, selected) {
  const article = document.createElement("article");
  article.className = "order-card";
  article.innerHTML = `
    <div class="order-card__head"><strong>Заказ #${escapeHTML(shortID(order.id))}</strong>${badge(order.status)}</div>
    <p class="order-card__meta">Создан ${formatDate(order.created_at)}</p>
    <p class="order-card__sum">${formatCurrency(order.total_minor)}</p>
    <button class="button button--ghost button--small" type="button" data-order-id="${escapeHTML(order.id)}" aria-pressed="${selected}">Подробнее</button>
  `;
  return article;
}
export function createOrderDetails(order) {
  const wrapper = document.createElement("section");
  wrapper.className = "order-details";
  const items = order.items.map((item) => `
    <article class="order-details__item">
      <div>
        <p class="order-details__item-name">${escapeHTML(item.name)}</p>
        <p class="order-details__item-meta">${Number(item.quantity)} шт. × ${formatCurrency(item.price_minor)}</p>
      </div>
      <strong class="order-details__item-sum">${formatCurrency(item.price_minor * item.quantity)}</strong>
    </article>
  `).join("");
  const payable = ["pending_payment", "processing_payment"].includes(order.status);
  const action = payable ? `<a class="button button--primary" href="${escapeHTML(paymentPage(order.id, order.status === "pending_payment"))}">${order.status === "pending_payment" ? "Оплатить заказ" : "Проверить оплату"}</a>` : "";
  wrapper.innerHTML = `
    <div class="order-details__head">
      <div><p class="section-label">Детали заказа</p><h2 class="order-details__title">Заказ #${escapeHTML(shortID(order.id))}</h2></div>
      ${badge(order.status)}
    </div>
    <p class="order-details__lead">${hints[order.status] || "Обновите страницу, чтобы уточнить статус."}</p>
    <dl class="order-details__meta"><div class="order-details__row"><dt>Итого</dt><dd>${formatCurrency(order.total_minor)}</dd></div></dl>
    <div class="order-details__items">${items}</div>
    <div class="order-details__actions">${action}<a class="button button--ghost" href="./catalog.html">В каталог</a></div>
  `;
  return wrapper;
}
