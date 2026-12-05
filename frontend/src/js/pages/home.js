import { BasePage } from "../core/base-page.js";
import { tokenStorage } from "../core/storage.js";

class HomePage extends BasePage {
  constructor() {
    super({ pageName: "home" });
    this.secondaryAction = null;
  }

  async init() {
    if (!(await this.mount())) {
      return;
    }

    this.secondaryAction = document.querySelector("[data-home-secondary-action]");
    this.configureActions();

    if (tokenStorage.hasToken()) {
      this.setStatus("Вы вошли в аккаунт. Можно продолжить покупки или открыть историю заказов.");
      return;
    }

    this.setStatus("Смотрите каталог и проверяйте наличие товаров перед заказом.");
  }

  configureActions() {
    if (!this.secondaryAction) {
      return;
    }

    if (tokenStorage.hasToken()) {
      this.secondaryAction.textContent = "Мои заказы";
      this.secondaryAction.href = "./orders.html";
      return;
    }

    this.secondaryAction.textContent = "Войти в аккаунт";
    this.secondaryAction.href = "./auth.html?redirect=index.html";
  }
}

new HomePage().init();
