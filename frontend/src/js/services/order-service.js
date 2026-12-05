import { request } from "../core/api-client.js";

export const orderService = {
  createOrder: ({ version, key }) => request("/orders", {
    method: "POST", auth: true,
    body: { cart_version: version }, headers: { "Idempotency-Key": key }
  }),
  listOrders: () => request("/orders", { auth: true }),
  getOrder: (id) => request(`/orders/${encodeURIComponent(id)}`, { auth: true }),
  startPayment: (id) => request(`/orders/${encodeURIComponent(id)}/payment`, { method: "POST", auth: true })
};

export function paymentPage(id, start = false) {
  const query = new URLSearchParams({ order_id: id });
  if (start) query.set("start", "1");
  return `./payment-result.html?${query}`;
}
