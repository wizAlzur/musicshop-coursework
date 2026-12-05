import { escapeHTML, formatCurrency } from "../shared/format.js";

export function createCartItem(item) {
  const article = document.createElement("article");
  article.className = "cart-item";
  article.dataset.productId = String(item.product_id);

  article.innerHTML = `
    <div class="cart-item__info">
      <p class="cart-item__name">${escapeHTML(item.name)}</p>
      <p class="cart-item__meta">Доступно: ${Number(item.available)} шт.</p>
      <p class="cart-item__unit">Цена за штуку: ${formatCurrency(item.price_minor)}</p>
    </div>
    <div class="cart-item__side">
      <div class="quantity-control">
        <button class="quantity-control__button" type="button" ${item.quantity <= 1 ? "disabled" : ""} aria-label="Уменьшить количество" data-cart-action="decrease" data-product-id="${escapeHTML(item.product_id)}">
          -
        </button>
        <input
          class="quantity-control__input"
          type="number"
          min="1"
          max="${Math.max(1, Math.min(item.available, 999))}"
          step="1"
          value="${Number(item.quantity)}"
          data-cart-quantity
          data-product-id="${escapeHTML(item.product_id)}"
          aria-label="Количество товара ${escapeHTML(item.name)}"
        />
        <button class="quantity-control__button" type="button" ${item.quantity >= Math.min(item.available, 999) ? "disabled" : ""} aria-label="Увеличить количество" data-cart-action="increase" data-product-id="${escapeHTML(item.product_id)}">
          +
        </button>
      </div>
      <strong class="cart-item__price">${formatCurrency(item.price_minor * item.quantity)}</strong>
      <button class="button button--ghost button--small" type="button" data-cart-action="remove" data-product-id="${escapeHTML(item.product_id)}">
        Удалить
      </button>
    </div>
  `;

  return article;
}
