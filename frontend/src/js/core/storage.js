const TOKEN_KEY = "musicshop_session";
const CHECKOUT_KEY = "musicshop_checkout";

export const tokenStorage = {
  getToken: () => localStorage.getItem(TOKEN_KEY),
  setToken(token) {
    if (this.getToken() !== token) checkoutStorage.clear();
    localStorage.setItem(TOKEN_KEY, token);
  },
  clear() {
    localStorage.removeItem(TOKEN_KEY);
    checkoutStorage.clear();
  },
  hasToken() { return Boolean(this.getToken()); }
};

export const checkoutStorage = {
  read() {
    const saved = JSON.parse(sessionStorage.getItem(CHECKOUT_KEY) || "null");
    if (saved?.token !== tokenStorage.getToken()) return null;
    return saved;
  },
  save(attempt) { sessionStorage.setItem(CHECKOUT_KEY, JSON.stringify({ ...attempt, token: tokenStorage.getToken() })); },
  clear() { sessionStorage.removeItem(CHECKOUT_KEY); }
};
