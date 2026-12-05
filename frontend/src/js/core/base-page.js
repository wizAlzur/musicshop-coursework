import { renderShell } from "../components/shell.js";
import { authService } from "../services/auth-service.js";
import { tokenStorage } from "./storage.js";

export function openLogin() {
  const page = location.pathname.split("/").pop() || "index.html";
  location.replace(`./auth.html?redirect=${encodeURIComponent(page + location.search)}`);
}

export class BasePage {
  constructor({ pageName, requireAuth = false }) {
    this.pageName = pageName;
    this.requireAuth = requireAuth;
  }

  async mount() {
    if (tokenStorage.hasToken()) {
      try { await authService.profile(); } catch (error) {
        if (error.status !== 401) this.setStatus(error.message);
      }
    }
    if (this.requireAuth && !tokenStorage.hasToken()) {
      openLogin();
      return false;
    }
    renderShell({ currentPage: this.pageName });
    return true;
  }

  setStatus(message) {
    const node = document.querySelector("[data-page-status]");
    if (node) node.textContent = message;
  }

  showError(error) {
    if (error.status === 401 && this.requireAuth) openLogin();
    else this.setStatus(error.message);
  }
}
