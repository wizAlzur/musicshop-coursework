import { BasePage } from "../core/base-page.js";
import { tokenStorage } from "../core/storage.js";
import { authService } from "../services/auth-service.js";

const validPages = new Set(["index.html", "catalog.html", "cart.html", "orders.html", "payment-result.html"]);
const params = new URLSearchParams(location.search);
const target = params.get("redirect") || "catalog.html";
const [page] = target.split("?");
const destination = validPages.has(page) ? `./${target}` : "./catalog.html";
const $ = (selector) => document.querySelector(selector);
const view = new BasePage({ pageName: "auth" });
await view.mount();
if (tokenStorage.hasToken()) location.replace(destination);

const form = $("[data-auth-form]");
const name = $("[data-auth-name]");
const password = $("[data-auth-password]");
const confirm = $("[data-auth-confirm]");
const submit = $("[data-auth-submit]");
const feedback = $("[data-auth-feedback]");
const tabs = [...document.querySelectorAll("[data-auth-mode]")];
let mode = "login";

function setMode(value) {
  mode = value === "register" ? "register" : "login";
  const register = mode === "register";
  for (const tab of tabs) {
    const active = tab.dataset.authMode === mode;
    tab.classList.toggle("auth-tabs__button--active", active);
    tab.setAttribute("aria-pressed", String(active));
  }
  for (const field of [name, confirm]) {
    field.closest("label").hidden = !register;
    field.required = register;
    field.disabled = !register;
  }
  password.autocomplete = register ? "new-password" : "current-password";
  submit.textContent = register ? "Создать аккаунт" : "Войти";
  $("[data-auth-hint]").textContent = register ? "Пароль должен содержать от 12 до 72 байт." : "Введите email и пароль своего аккаунта.";
  feedback.hidden = true;
}
for (const tab of tabs) tab.addEventListener("click", () => setMode(tab.dataset.authMode));
for (const toggle of document.querySelectorAll("[data-password-toggle]")) {
  toggle.addEventListener("click", () => {
    const field = $(toggle.dataset.passwordToggle);
    const show = field.type === "password";
    field.type = show ? "text" : "password";
    toggle.textContent = show ? "Скрыть" : "Показать";
    toggle.setAttribute("aria-pressed", String(show));
  });
}
form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (submit.disabled || !form.reportValidity()) return;
  const register = mode === "register";
  const credentials = { email: $("[data-auth-email]").value.trim(), password: password.value };
  submit.disabled = true;
  for (const tab of tabs) tab.disabled = true;
  feedback.hidden = true;
  try {
    if (register) {
      if (!name.value.trim()) throw new Error("Введите имя.");
      const length = new TextEncoder().encode(password.value).length;
      if (length < 12 || length > 72) throw new Error("Пароль должен содержать от 12 до 72 байт.");
      if (password.value !== confirm.value) throw new Error("Пароли не совпадают.");
      await authService.register({ ...credentials, name: name.value.trim() });
      setMode("login");
    }
    await authService.login(credentials);
    location.replace(destination);
  } catch (error) {
    feedback.textContent = error.message;
    feedback.hidden = false;
    feedback.classList.add("auth-form__feedback--error");
  } finally {
    submit.disabled = false;
    for (const tab of tabs) tab.disabled = false;
  }
});
setMode(params.get("mode"));
