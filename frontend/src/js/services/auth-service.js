import { request } from "../core/api-client.js";
import { tokenStorage } from "../core/storage.js";

export const authService = {
  register: (details) => request("/auth/register", { method: "POST", body: details }),
  async login(details) {
    const session = await request("/auth/login", { method: "POST", body: details });
    tokenStorage.setToken(session.access_token);
    return session;
  },
  profile: () => request("/auth/me", { auth: true }),
  async logout() {
    try { await request("/auth/logout", { method: "POST", auth: true }); }
    catch (error) { if (error.status !== 401) throw error; }
    tokenStorage.clear();
  }
};
