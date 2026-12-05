import { createOrderCard, createOrderDetails, getOrderStatusLabel } from "../components/order-card.js";
import { BasePage } from "../core/base-page.js";
import { orderService } from "../services/order-service.js";
import { emptyState, isOrderID, shortID } from "../shared/format.js";

const view = new BasePage({ pageName: "orders", requireAuth: true });
const $ = (selector) => document.querySelector(selector);
const list = $("[data-orders-list]");
const details = $("[data-order-details]");
const summary = $("[data-orders-summary-status]");
const selection = $("[data-order-selection-summary]");
let orders = [];
let selected;

function renderList() {
  list.replaceChildren(...orders.map((order) => createOrderCard(order, selected === order.id)));
  if (!orders.length) list.append(emptyState("Заказов пока нет", "Оформленные покупки появятся здесь."));
}
async function select(id) {
  selected = id;
  renderList();
  selection.textContent = "Загружаем заказ…";
  try {
    const order = await orderService.getOrder(id);
    if (selected !== id) return;
    orders = orders.map((entry) => entry.id === id ? order : entry);
    renderList();
    details.replaceChildren(createOrderDetails(order));
    selection.textContent = `Заказ #${shortID(id)} · ${getOrderStatusLabel(order.status)}`;
    history.replaceState(null, "", `./orders.html?order_id=${encodeURIComponent(id)}`);
  } catch (error) {
    if (selected !== id) return;
    details.replaceChildren(emptyState("Заказ недоступен", error.message));
    view.showError(error);
  }
}
list.addEventListener("click", (event) => {
  const button = event.target.closest("[data-order-id]");
  if (button) void select(button.dataset.orderId);
});
if (await view.mount()) {
  try {
    orders = (await orderService.listOrders()).items;
    renderList();
    summary.textContent = `Заказов в истории: ${orders.length}`;
    view.setStatus(orders.length ? "Выберите заказ, чтобы посмотреть состав и статус." : "Оформите первый заказ из корзины.");
    const id = new URLSearchParams(location.search).get("order_id");
    if (isOrderID(id)) await select(id);
  } catch (error) {
    list.replaceChildren(emptyState("История заказов недоступна", error.message));
    view.showError(error);
  }
}
