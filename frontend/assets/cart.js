const state = {
  user: null,
  cart: { items: [], total: 0, count: 0 },
};

let els = {};

document.addEventListener('DOMContentLoaded', init);

async function init() {
  els = {
    content: document.getElementById('cartContent'),
    cartCount: document.getElementById('cartCount'),
    sessionHint: document.getElementById('sessionHint'),
    loginLink: document.getElementById('loginLink'),
    logoutBtn: document.getElementById('logoutBtn'),
    adminLink: document.getElementById('adminLink'),
  };

  bindEvents();

  await loadUser();
  await loadCart();
  renderCart();
}

function bindEvents() {
  els.content.addEventListener('click', async (event) => {
    const inc = event.target.closest('[data-inc]');
    if (inc) {
      await mutate(`/cart/books/${inc.dataset.inc}/increment`, { method: 'POST' });
      return;
    }

    const dec = event.target.closest('[data-dec]');
    if (dec) {
      await mutate(`/cart/books/${dec.dataset.dec}/decrement`, { method: 'POST' });
      return;
    }

    const del = event.target.closest('[data-del]');
    if (del) {
      await mutate(`/cart/books/${del.dataset.del}`, { method: 'DELETE' });
      return;
    }

    if (event.target.closest('#clearCart')) {
      if (await mutate('/cart', { method: 'DELETE' })) {
        toast('Корзина очищена');
      }
    }
  });

  els.logoutBtn.addEventListener('click', async () => {
    try {
      await api('/auth/logout', { method: 'POST' });
    } catch (error) {
      // Даже если запрос не прошёл, уводим в каталог.
    }
    window.location.href = '/';
  });
}

async function loadUser() {
  try {
    state.user = await api('/auth/me');
  } catch (error) {
    state.user = null;
  }
  renderHeader();
}

function renderHeader() {
  const loggedIn = Boolean(state.user);
  const isAdmin = loggedIn && state.user.role === 'admin';
  els.loginLink.hidden = loggedIn;
  els.logoutBtn.hidden = !loggedIn;
  els.sessionHint.hidden = !isAdmin;
  els.adminLink.hidden = !isAdmin;

  if (isAdmin) {
    els.sessionHint.textContent = `Вы вошли как ${state.user.login}`;
  }
}

async function loadCart() {
  if (!state.user) {
    state.cart = { items: [], total: 0, count: 0 };
    return;
  }

  try {
    state.cart = await api('/cart');
  } catch (error) {
    state.cart = { items: [], total: 0, count: 0 };
    toast(error.message);
  }
}

function renderCart() {
  els.cartCount.textContent = state.cart.count;

  if (!state.user) {
    els.content.innerHTML = `
      <div class="panel cart-empty">
        <p>Войдите, чтобы посмотреть корзину и добавить книги.</p>
        <a class="btn" href="/login.html">Войти</a>
      </div>`;
    return;
  }

  if (!state.cart.items.length) {
    els.content.innerHTML = `
      <div class="panel cart-empty">
        <p>Корзина пуста.</p>
        <a class="btn" href="/">Перейти в каталог</a>
      </div>`;
    return;
  }

  els.content.innerHTML = `
    <div class="panel cart-panel">
      <div class="cart-lines">${state.cart.items.map(cartLine).join('')}</div>
      <div class="cart-summary">
        <div class="cart-total">
          <span>Товаров: ${state.cart.count}</span>
          <strong>${money(state.cart.total)}</strong>
        </div>
        <button id="clearCart" class="btn ghost">Очистить корзину</button>
      </div>
    </div>`;
}

function cartLine(item) {
  const details = [item.author, item.published_on].filter(Boolean).map(escapeHtml).join(' · ');

  return `
    <div class="cart-line">
      <div class="cart-line-info">
        <div class="cart-line-title">${escapeHtml(item.title)}</div>
        <div class="cart-line-meta">${details}</div>
        <div class="qty">
          <button data-dec="${item.book_id}" aria-label="Убрать одну">−</button>
          <span>${item.quantity}</span>
          <button data-inc="${item.book_id}" aria-label="Добавить одну">+</button>
          <button class="link-danger" data-del="${item.book_id}">Удалить</button>
        </div>
      </div>
      <div class="cart-line-side">
        <div class="cart-line-sum">${money(item.price * item.quantity)}</div>
        <div class="cart-line-meta">${item.quantity} × ${money(item.price)}</div>
      </div>
    </div>`;
}

async function mutate(path, options) {
  if (!state.user) {
    window.location.href = '/login.html';
    return false;
  }

  try {
    state.cart = await api(path, options);
    renderCart();
    return true;
  } catch (error) {
    if (error.status === 401) {
      window.location.href = '/login.html';
      return false;
    }
    toast(error.message);
    return false;
  }
}
