const rubles = new Intl.NumberFormat("ru-RU", { style: "currency", currency: "RUB", maximumFractionDigits: 0 });
const kopecks = new Intl.NumberFormat("ru-RU", { style: "currency", currency: "RUB" });
const date = new Intl.DateTimeFormat("ru-RU", { dateStyle: "medium" });

export const formatCurrency = (minor) => (minor % 100 ? kopecks : rubles).format(Number(minor) / 100);
export const formatDate = (value) => date.format(new Date(value));
export const shortID = (value) => String(value).slice(0, 8);
export const isOrderID = (value) => typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);

export function escapeHTML(value) {
  const chars = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };
  return String(value ?? "").replace(/[&<>"']/g, (char) => chars[char]);
}

export function emptyState(title, text) {
  const node = document.createElement("div");
  node.className = "empty-state";
  node.innerHTML = `<h2 class="empty-state__title">${escapeHTML(title)}</h2><p class="empty-state__text">${escapeHTML(text)}</p>`;
  return node;
}
