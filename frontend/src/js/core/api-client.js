import { tokenStorage } from "./storage.js";

export class ApiError extends Error {
  constructor(message, status) {
    super(message);
    this.status = status;
  }
}

export async function request(path, { method = "GET", body, auth = false, headers = {}, signal } = {}) {
  const token = auth ? tokenStorage.getToken() : null;
  const finalHeaders = new Headers({ Accept: "application/json", ...headers });
  if (token) finalHeaders.set("Authorization", `Bearer ${token}`);
  if (body !== undefined) finalHeaders.set("Content-Type", "application/json");

  let response;
  try {
    response = await fetch(`/api${path}`, {
      method, headers: finalHeaders, signal,
      body: body === undefined ? undefined : JSON.stringify(body)
    });
  } catch (error) {
    if (error.name === "AbortError") throw error;
    throw new ApiError("Нет связи с магазином. Попробуйте ещё раз.", 0);
  }
  if (response.status === 401 && token && tokenStorage.getToken() === token) tokenStorage.clear();
  const payload = await response.json().catch(() => null);
  if (!response.ok) {
    throw new ApiError(payload?.error?.message || `Не удалось выполнить запрос (${response.status}).`, response.status);
  }
  if (payload === null) throw new ApiError("Сервер вернул неполный ответ. Попробуйте ещё раз.", 0);
  return payload;
}
