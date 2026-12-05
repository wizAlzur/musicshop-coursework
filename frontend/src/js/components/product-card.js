import guitarPlaceholderUrl from "../../assets/guitar-placeholder.svg";
import { escapeHTML, formatCurrency } from "../shared/format.js";

function getStockLabel(inventory) {
  if (inventory <= 0) {
    return "Нет в наличии";
  }

  if (inventory <= 3) {
    return `Осталось ${inventory} шт.`;
  }

  return "В наличии";
}

function getStockModifier(inventory) {
  if (inventory <= 0) {
    return " stock-badge--empty";
  }

  if (inventory <= 3) {
    return " stock-badge--warning";
  }

  return " stock-badge--available";
}

export function createProductCard(product, options = {}) {
  const article = document.createElement("article");
  article.className = "product-card";
  article.dataset.productId = String(product.id);

  const description =
    product.description?.trim() || "Описание товара появится после наполнения каталога.";
  let imageSrc = guitarPlaceholderUrl;
  try {
    const image = new URL(product.image_url);
    if (["http:", "https:"].includes(image.protocol)) imageSrc = image.href;
  } catch { /* Use the placeholder for an absent or invalid image. */ }
  const imageAlt = product.name ? `${product.name} — изображение товара` : "Изображение товара";

  const actionLabel =
    options.actionLabel || (product.available > 0 ? "В корзину" : "Нет в наличии");
  const actionDisabled =
    options.actionDisabled !== undefined ? options.actionDisabled : product.available <= 0;
  const actionName = options.actionName || "";
  const actionAttrs = actionName
    ? `data-product-action="${escapeHTML(actionName)}" data-product-id="${escapeHTML(product.id)}"`
    : "";

  article.innerHTML = `
    <div class="product-card__media${imageSrc !== guitarPlaceholderUrl ? " product-card__media--photo" : ""}">
      <img
        class="product-card__image"
        src="${escapeHTML(imageSrc)}"
        alt="${escapeHTML(imageAlt)}"
        loading="lazy"
      />
      <div class="product-card__media-glow"></div>
    </div>
    <div class="product-card__body">
      <div class="product-card__top">
        <span class="stock-badge${getStockModifier(product.available)}">${getStockLabel(product.available)}</span>
      </div>
      <h2 class="product-card__title">${escapeHTML(product.name)}</h2>
      <p class="product-card__text">${escapeHTML(description)}</p>
      <div class="product-card__footer">
        <span class="price-tag">${formatCurrency(product.price_minor)}</span>
        <button
          class="button button--secondary"
          type="button"
          ${actionDisabled ? "disabled" : ""}
          ${actionAttrs}
        >
          ${escapeHTML(actionLabel)}
        </button>
      </div>
    </div>
  `;

  article.querySelector("img").addEventListener("error", (event) => {
    event.currentTarget.parentElement.classList.remove("product-card__media--photo");
    event.currentTarget.src = guitarPlaceholderUrl;
  }, { once: true });
  return article;
}

export function createProductCardSkeleton() {
  const article = document.createElement("article");
  article.className = "product-card product-card--loading";
  article.setAttribute("aria-hidden", "true");

  article.innerHTML = `
    <div class="product-card__media">
      <div class="product-card__media-glow"></div>
    </div>
    <div class="product-card__body">
      <div class="product-card__top">
        <span class="product-card__skeleton-chip"></span>
      </div>
      <span class="product-card__skeleton-line product-card__skeleton-line--title"></span>
      <span class="product-card__skeleton-line"></span>
      <span class="product-card__skeleton-line product-card__skeleton-line--short"></span>
      <div class="product-card__footer">
        <span class="product-card__skeleton-line product-card__skeleton-line--price"></span>
        <span class="product-card__skeleton-button"></span>
      </div>
    </div>
  `;

  return article;
}
