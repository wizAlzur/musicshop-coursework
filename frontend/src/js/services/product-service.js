import { request } from "../core/api-client.js";

export const productService = {
  list(query, limit, offset, signal) {
    const params = new URLSearchParams({ q: query, limit, offset });
    return request(`/products?${params}`, { signal });
  }
};
