const state = {
  user: null,
  genres: [],
  books: [],
  cart: { items: [], total: 0, count: 0 },
  genreId: null,
  sort: 'title',
};

let els = {};

document.addEventListener('DOMContentLoaded', init);

async function init() {
  els = {
    sort: document.getElementById('sortSelect'),
    genreList: document.getElementById('genreList'),
    grid: document.getElementById('bookGrid'),
    resultCount: document.getElementById('resultCount'),
    empty: document.getElementById('emptyState'),
    cartCount: document.getElementById('cartCount'),
    sessionHint: document.getElementById('sessionHint'),
    loginLink: document.getElementById('loginLink'),
    logoutBtn: document.getElementById('logoutBtn'),
    adminLink: document.getElementById('adminLink'),
  };

  bindEvents();

  await loadUser();
  await loadGenres();
  await Promise.all([loadBooks(), loadCart()]);
}

function bindEvents() {
  els.sort.addEventListener('change', () => {
    state.sort = els.sort.value;
    loadBooks();
  });

  els.genreList.addEventListener('click', (event) => {
    const button = event.target.closest('[data-genre]');
    if (!button) {
      return;
    }
    const raw = button.dataset.genre;
    state.genreId = raw ? Number(raw) : null;
    renderGenres();
    loadBooks();
  });

  els.grid.addEventListener('click', (event) => {
    const button = event.target.closest('[data-add]');
    if (button) {
      addBook(Number(button.dataset.add));
    }
  });

  els.logoutBtn.addEventListener('click', async () => {
    try {
      await api('/auth/logout', { method: 'POST' });
    } catch (error) {
      // Даже если запрос не прошёл, перезагружаем страницу.
    }
    window.location.reload();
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

async function loadGenres() {
  try {
    state.genres = (await api('/genres')) || [];
  } catch (error) {
    state.genres = [];
    toast(error.message);
  }
  renderGenres();
}

function renderGenres() {
  const items = [{ id: null, name: 'Все книги' }, ...state.genres];
  els.genreList.innerHTML = items
    .map((genre) => {
      const active = state.genreId === genre.id ? ' active' : '';
      return `<button class="genre-btn${active}" data-genre="${genre.id ?? ''}">${escapeHtml(genre.name)}</button>`;
    })
    .join('');
}

async function loadBooks() {
  const params = new URLSearchParams();
  if (state.genreId) {
    params.set('genre_id', state.genreId);
  }
  params.set('sort', state.sort);

  try {
    state.books = (await api('/books?' + params.toString())) || [];
  } catch (error) {
    state.books = [];
    toast(error.message);
  }
  renderBooks();
}

function renderBooks() {
  els.resultCount.textContent = `Найдено книг: ${state.books.length}`;
  els.empty.hidden = state.books.length > 0;
  els.grid.innerHTML = state.books.map(bookCard).join('');
}

function bookCard(book) {
  const qty = quantityInCart(book.id);
  const genreName = book.genre && book.genre.name ? book.genre.name : 'Без жанра';
  const stockText = book.stock > 0 ? `В наличии: ${book.stock}` : 'Нет в наличии';

  return `
    <article class="book-card">
      <div class="book-cover">
        <span class="cover-genre">${escapeHtml(genreName)}</span>
        <h3 class="cover-title">${escapeHtml(book.title)}</h3>
        <p class="cover-author">${escapeHtml(book.author)}</p>
        <span class="cover-year">${escapeHtml(book.published_on || '—')}</span>
      </div>
      <div class="book-info">
        <div class="book-price-row">
          <span class="book-price">${money(book.price)}</span>
          <span class="book-stock">${stockText}</span>
        </div>
        <div class="book-actions">
          <button class="btn-add" data-add="${book.id}" ${book.stock <= 0 ? 'disabled' : ''} title="Добавить в корзину">+</button>
          ${qty > 0 ? `<span class="in-cart">в корзине: ${qty}</span>` : '<span class="muted small">в корзину</span>'}
        </div>
      </div>
    </article>`;
}

function quantityInCart(bookId) {
  const item = state.cart.items.find((entry) => entry.book_id === bookId);
  return item ? item.quantity : 0;
}

async function loadCart() {
  if (!state.user) {
    state.cart = { items: [], total: 0, count: 0 };
    renderCartBadge();
    renderBooks();
    return;
  }

  try {
    state.cart = await api('/cart');
  } catch (error) {
    state.cart = { items: [], total: 0, count: 0 };
  }
  renderCartBadge();
  renderBooks();
}

function renderCartBadge() {
  els.cartCount.textContent = state.cart.count;
}

async function addBook(bookId) {
  if (!state.user) {
    window.location.href = '/login.html';
    return;
  }
  if (await mutate('/cart/items', { method: 'POST', body: { book_id: bookId } })) {
    toast('Книга добавлена в корзину');
  }
}

async function mutate(path, options) {
  if (!state.user) {
    window.location.href = '/login.html';
    return false;
  }

  try {
    state.cart = await api(path, options);
    renderCartBadge();
    renderBooks();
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
