async function api(path, options = {}) {
  const opts = { credentials: 'same-origin', ...options };

  if (opts.body && typeof opts.body !== 'string') {
    opts.headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
    opts.body = JSON.stringify(opts.body);
  }

  const response = await fetch('/api' + path, opts);
  const text = await response.text();

  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch (error) {
      data = null;
    }
  }

  if (!response.ok) {
    const err = new Error((data && data.error) || 'Ошибка запроса');
    err.status = response.status;
    throw err;
  }

  return data;
}

function money(value) {
  return new Intl.NumberFormat('ru-RU').format(Number(value) || 0) + ' ₽';
}

function escapeHtml(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

let toastTimer = null;

function toast(message) {
  const element = document.getElementById('toast');
  if (!element) {
    return;
  }
  element.textContent = message;
  element.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => element.classList.remove('show'), 2400);
}
