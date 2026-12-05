import { request } from "../core/api-client.js";

export class CartService {
  async getCart() {
    return request("/cart", { auth: true });
  }

  async addItem(productId, quantity) {
    return request("/cart/items", {
      method: "POST",
      auth: true,
      body: { product_id: productId, quantity }
    });
  }

  async updateItem(productId, quantity) {
    return request(`/cart/items/${encodeURIComponent(productId)}`, {
      method: "PUT",
      auth: true,
      body: { quantity }
    });
  }

  async removeItem(productId) {
    return request(`/cart/items/${encodeURIComponent(productId)}`, {
      method: "DELETE",
      auth: true
    });
  }

  async clear() {
    return request("/cart", {
      method: "DELETE",
      auth: true
    });
  }
}

export const cartService = new CartService();
