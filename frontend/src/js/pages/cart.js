import { createCartItem } from "../components/cart-item.js";
import { showToast } from "../components/toast.js";
import { BasePage } from "../core/base-page.js";
import { checkoutStorage } from "../core/storage.js";
import { cartService } from "../services/cart-service.js";
import { orderService, paymentPage } from "../services/order-service.js";
import { emptyState, formatCurrency } from "../shared/format.js";

const view = new BasePage({ pageName: "cart", requireAuth: true });
const $ = (selector) => document.querySelector(selector);
const list = $("[data-cart-list]");
const checkout = $("[data-cart-checkout]");
const clear = $("[data-cart-clear]");
const summary = $("[data-cart-summary-status]");
let cart;
let busy = false;

function render() {
  const items = cart?.items || [];
  const attempt = checkoutStorage.read();
  list.replaceChildren(...items.map(createCartItem));
  if (!items.length) list.append(emptyState("Корзина пуста", "Выберите товары в каталоге."));
  $("[data-cart-count]").textContent = items.reduce((total, item) => total + item.quantity, 0);
  $("[data-cart-total]").textContent = formatCurrency(cart?.total_minor || 0);
  const unavailable = items.some((item) => item.quantity > item.available);
  checkout.disabled = busy || (!attempt && (!items.length || unavailable));
  checkout.textContent = attempt ? "Повторить оформление" : "Оформить заказ";
  clear.disabled = busy || !items.length;
  summary.textContent = attempt ? "Уточните результат предыдущего оформления." : unavailable ? "Измените количество товаров с недостаточным остатком." : "Сумма рассчитана магазином.";
}
async function load() {
  try { cart = await cartService.getCart(); }
  catch (error) { view.showError(error); }
  render();
}
async function mutate(action) {
  if (busy) return;
  busy = true;
  render();
  try {
    cart = await action();
    view.setStatus("Корзина обновлена.");
  } catch (error) {
    view.showError(error);
    if (error.status === 409) await load();
  } finally {
    busy = false;
    render();
  }
}
list.addEventListener("click", (event) => {
  const button = event.target.closest("[data-cart-action]");
  if (!button) return;
  const item = cart?.items.find((entry) => entry.product_id === button.dataset.productId);
  if (!item) return;
  const action = button.dataset.cartAction;
  if (action === "remove") void mutate(() => cartService.removeItem(item.product_id));
  if (action === "increase" && item.quantity < Math.min(item.available, 999)) void mutate(() => cartService.updateItem(item.product_id, item.quantity + 1));
  if (action === "decrease" && item.quantity > 1) void mutate(() => cartService.updateItem(item.product_id, item.quantity - 1));
});
list.addEventListener("change", (event) => {
  const field = event.target.closest("[data-cart-quantity]");
  if (!field) return;
  const item = cart?.items.find((entry) => entry.product_id === field.dataset.productId);
  if (!item) return;
  const quantity = field.valueAsNumber;
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > Math.min(999, item.available)) {
    field.value = item.quantity;
    showToast("Укажите количество в пределах доступного остатка.");
    return;
  }
  if (quantity !== item.quantity) void mutate(() => cartService.updateItem(item.product_id, quantity));
});
clear.addEventListener("click", () => void mutate(() => cartService.clear()));
checkout.addEventListener("click", async () => {
  if (busy || checkout.disabled) return;
  const attempt = checkoutStorage.read() || { key: crypto.randomUUID(), version: cart.version };
  checkoutStorage.save(attempt);
  busy = true;
  render();
  view.setStatus("Оформляем заказ…");
  try {
    const order = await orderService.createOrder(attempt);
    checkoutStorage.clear();
    location.assign(paymentPage(order.id, true));
  } catch (error) {
    if ([400, 409].includes(error.status)) checkoutStorage.clear();
    view.showError(error);
    if (error.status === 409) await load();
  } finally {
    busy = false;
    render();
  }
});
if (await view.mount()) {
  await load();
  if (cart) view.setStatus("Проверьте количество товаров перед оформлением.");
}
