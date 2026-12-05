import { createProductCard, createProductCardSkeleton } from "../components/product-card.js";
import { showToast } from "../components/toast.js";
import { BasePage, openLogin } from "../core/base-page.js";
import { tokenStorage } from "../core/storage.js";
import { cartService } from "../services/cart-service.js";
import { productService } from "../services/product-service.js";
import { emptyState } from "../shared/format.js";

const view = new BasePage({ pageName: "catalog" });
const $ = (selector) => document.querySelector(selector);
const form = $("[data-catalog-toolbar]");
const input = $("[data-catalog-search]");
const clear = $("[data-catalog-clear]");
const grid = $("[data-catalog-grid]");
const summary = $("[data-catalog-summary]");
const pager = $(".catalog-pagination");
const prev = $("[data-prev]");
const next = $("[data-next]");
const limit = 12;
let offset = 0;
let query = new URLSearchParams(location.search).get("q")?.slice(0, 200) || "";
let pending;
if (query && !input.value) input.value = query;

async function load() {
  pending?.abort();
  const request = new AbortController();
  pending = request;
  clear.disabled = !input.value;
  prev.disabled = next.disabled = true;
  grid.replaceChildren(...Array.from({ length: 3 }, createProductCardSkeleton));
  view.setStatus("Загружаем товары…");
  try {
    const { items, total } = await productService.list(query, limit, offset, request.signal);
    if (request.signal.aborted) return;
    const start = total ? offset + 1 : 0;
    summary.textContent = `Товары ${start}–${offset + items.length} из ${total}`;
    grid.replaceChildren(...items.map((item) => createProductCard(item, { actionName: "add-to-cart" })));
    if (!items.length) grid.append(emptyState("Товары не найдены", "Попробуйте изменить поисковый запрос."));
    pager.hidden = total <= limit;
    prev.disabled = offset === 0;
    next.disabled = offset + limit >= total || offset + limit > 100000;
    $("[data-current-page]").textContent = `Страница ${Math.floor(offset / limit) + 1} из ${Math.ceil(total / limit) || 1}`;
    view.setStatus(items.length ? "Выберите товар и добавьте его в корзину." : "По этому запросу нет товаров.");
  } catch (error) {
    if (request.signal.aborted) return;
    const retry = emptyState("Каталог недоступен", error.message);
    const button = document.createElement("button");
    button.className = "button button--secondary";
    button.textContent = "Повторить";
    button.addEventListener("click", load);
    retry.append(button);
    grid.replaceChildren(retry);
    pager.hidden = true;
    view.setStatus(error.message);
  }
}
function search() {
  query = input.value.trim();
  offset = 0;
  const params = new URLSearchParams();
  if (query) params.set("q", query);
  history.replaceState(null, "", location.pathname + (query ? `?${params}` : ""));
  void load();
}
form.addEventListener("submit", (event) => { event.preventDefault(); search(); });
input.addEventListener("input", () => { clear.disabled = !input.value; });
clear.addEventListener("click", () => { input.value = ""; search(); input.focus(); });
prev.addEventListener("click", () => { offset = Math.max(0, offset - limit); void load(); });
next.addEventListener("click", () => { offset += limit; void load(); });
grid.addEventListener("click", async (event) => {
  const button = event.target.closest('[data-product-action="add-to-cart"]');
  if (!button) return;
  if (!tokenStorage.hasToken()) return openLogin();
  button.disabled = true;
  try {
    await cartService.addItem(button.dataset.productId, 1);
    showToast("Товар добавлен в корзину");
    view.setStatus("Товар добавлен в корзину.");
  } catch (error) {
    if (error.status === 401) openLogin();
    else showToast(error.message);
  } finally {
    button.disabled = false;
  }
});
await view.mount();
$("[data-catalog-auth-hint]").textContent = tokenStorage.hasToken() ? "Вы можете добавлять товары в корзину." : "Чтобы добавить товар в корзину, войдите в аккаунт.";
await load();
