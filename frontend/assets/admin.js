const state = {
  user: null,
  books: [],
  genres: [],
  tab: 'books',
};

const els = {};

document.addEventListener('DOMContentLoaded', init);

async function init() {
  els.sessionHint = document.getElementById('sessionHint');
  els.noAccess = document.getElementById('noAccess');
  els.adminContent = document.getElementById('adminContent');
  els.booksPanel = document.getElementById('booksPanel');
  els.genresPanel = document.getElementById('genresPanel');
  els.booksBody = document.getElementById('booksBody');
  els.genresBody = document.getElementById('genresBody');
  els.addBookBtn = document.getElementById('addBookBtn');
  els.addGenreBtn = document.getElementById('addGenreBtn');
  els.logoutBtn = document.getElementById('logoutBtn');

  els.bookDialog = document.getElementById('bookDialog');
  els.bookForm = document.getElementById('bookForm');
  els.bookDialogTitle = document.getElementById('bookDialogTitle');
  els.bookId = document.getElementById('bookId');
  els.bookTitle = document.getElementById('bookTitle');
  els.bookAuthor = document.getElementById('bookAuthor');
  els.bookGenre = document.getElementById('bookGenre');
  els.bookPublished = document.getElementById('bookPublished');
  els.bookPrice = document.getElementById('bookPrice');
  els.bookStock = document.getElementById('bookStock');
  els.bookDescription = document.getElementById('bookDescription');
  els.bookError = document.getElementById('bookError');

  els.genreDialog = document.getElementById('genreDialog');
  els.genreForm = document.getElementById('genreForm');
  els.genreDialogTitle = document.getElementById('genreDialogTitle');
  els.genreId = document.getElementById('genreId');
  els.genreName = document.getElementById('genreName');
  els.genreDescription = document.getElementById('genreDescription');
  els.genreError = document.getElementById('genreError');

  bindEvents();

  try {
    state.user = await api('/auth/me');
  } catch (error) {
    window.location.href = '/login.html';
    return;
  }

  if (state.user.role === 'admin') {
    els.sessionHint.hidden = false;
    els.sessionHint.textContent = `Вы вошли как ${state.user.login}`;
  }

  if (state.user.role !== 'admin') {
    els.noAccess.hidden = false;
    return;
  }

  els.adminContent.hidden = false;
  await loadGenres();
  await loadBooks();
}

function bindEvents() {
  document.querySelectorAll('.admin-tabs .tab').forEach((tab) => {
    tab.addEventListener('click', () => setTab(tab.dataset.tab));
  });

  els.addBookBtn.addEventListener('click', () => {
    if (!state.genres.length) {
      toast('Сначала добавьте хотя бы один жанр');
      setTab('genres');
      return;
    }
    openBookDialog(null);
  });

  els.addGenreBtn.addEventListener('click', () => openGenreDialog(null));

  document.querySelectorAll('dialog [data-close]').forEach((button) => {
    button.addEventListener('click', () => button.closest('dialog').close());
  });

  els.bookForm.addEventListener('submit', saveBook);
  els.genreForm.addEventListener('submit', saveGenre);

  els.booksBody.addEventListener('click', handleBookActions);
  els.genresBody.addEventListener('click', handleGenreActions);

  els.logoutBtn.addEventListener('click', async () => {
    try {
      await api('/auth/logout', { method: 'POST' });
    } catch (error) {
      // Переходим на вход в любом случае.
    }
    window.location.href = '/login.html';
  });
}

function setTab(tab) {
  state.tab = tab;
  document.querySelectorAll('.admin-tabs .tab').forEach((button) => {
    button.classList.toggle('active', button.dataset.tab === tab);
  });
  els.booksPanel.hidden = tab !== 'books';
  els.genresPanel.hidden = tab !== 'genres';
}

async function loadGenres() {
  try {
    state.genres = (await api('/genres')) || [];
  } catch (error) {
    state.genres = [];
    toast(error.message);
  }
  renderGenres();
  renderGenreOptions();
}

function renderGenres() {
  if (!state.genres.length) {
    els.genresBody.innerHTML = '<tr><td colspan="4" class="empty">Жанров пока нет</td></tr>';
    return;
  }

  els.genresBody.innerHTML = state.genres
    .map(
      (genre) => `
      <tr>
        <td>${genre.id}</td>
        <td><strong>${escapeHtml(genre.name)}</strong></td>
        <td>${escapeHtml(genre.description || '—')}</td>
        <td class="row-actions">
          <button class="btn ghost small" data-edit-genre="${genre.id}">Изменить</button>
          <button class="btn danger small" data-del-genre="${genre.id}">Удалить</button>
        </td>
      </tr>`
    )
    .join('');
}

function renderGenreOptions() {
  els.bookGenre.innerHTML = state.genres
    .map((genre) => `<option value="${genre.id}">${escapeHtml(genre.name)}</option>`)
    .join('');
}

async function loadBooks() {
  try {
    state.books = (await api('/books?sort=new')) || [];
  } catch (error) {
    state.books = [];
    toast(error.message);
  }
  renderBooks();
}

function renderBooks() {
  if (!state.books.length) {
    els.booksBody.innerHTML = '<tr><td colspan="7" class="empty">Книг пока нет</td></tr>';
    return;
  }

  els.booksBody.innerHTML = state.books
    .map(
      (book) => `
      <tr>
        <td>${book.id}</td>
        <td>
          <strong>${escapeHtml(book.title)}</strong>
          <div class="muted small">${escapeHtml(book.author)}</div>
        </td>
        <td>${escapeHtml(book.genre ? book.genre.name : '—')}</td>
        <td>${escapeHtml(book.published_on || '—')}</td>
        <td>${money(book.price)}</td>
        <td>${book.stock}</td>
        <td class="row-actions">
          <button class="btn ghost small" data-edit-book="${book.id}">Изменить</button>
          <button class="btn danger small" data-del-book="${book.id}">Удалить</button>
        </td>
      </tr>`
    )
    .join('');
}

function openBookDialog(book) {
  els.bookForm.reset();
  els.bookError.textContent = '';
  els.bookId.value = book ? book.id : '';
  els.bookDialogTitle.textContent = book ? 'Изменить книгу' : 'Новая книга';
  els.bookTitle.value = book ? book.title : '';
  els.bookAuthor.value = book ? book.author : '';
  els.bookPublished.value = book ? book.published_on : '';
  els.bookPrice.value = book ? book.price : 0;
  els.bookStock.value = book ? book.stock : 0;
  els.bookDescription.value = book ? book.description : '';
  els.bookGenre.value = book ? String(book.genre_id) : String(state.genres[0]?.id ?? '');
  els.bookDialog.showModal();
}

function openGenreDialog(genre) {
  els.genreForm.reset();
  els.genreError.textContent = '';
  els.genreId.value = genre ? genre.id : '';
  els.genreDialogTitle.textContent = genre ? 'Изменить жанр' : 'Новый жанр';
  els.genreName.value = genre ? genre.name : '';
  els.genreDescription.value = genre ? genre.description : '';
  els.genreDialog.showModal();
}

async function saveBook(event) {
  event.preventDefault();
  els.bookError.textContent = '';

  const id = els.bookId.value;
  const payload = {
    genre_id: Number(els.bookGenre.value),
    title: els.bookTitle.value.trim(),
    author: els.bookAuthor.value.trim(),
    published_on: els.bookPublished.value.trim(),
    price: Number(els.bookPrice.value) || 0,
    stock: Number(els.bookStock.value) || 0,
    description: els.bookDescription.value.trim(),
  };

  try {
    if (id) {
      await api('/admin/books/' + id, { method: 'PUT', body: payload });
    } else {
      await api('/admin/books', { method: 'POST', body: payload });
    }
    els.bookDialog.close();
    toast(id ? 'Книга обновлена' : 'Книга добавлена');
    await loadBooks();
  } catch (error) {
    els.bookError.textContent = error.message;
  }
}

async function saveGenre(event) {
  event.preventDefault();
  els.genreError.textContent = '';

  const id = els.genreId.value;
  const payload = {
    name: els.genreName.value.trim(),
    description: els.genreDescription.value.trim(),
  };

  try {
    if (id) {
      await api('/admin/genres/' + id, { method: 'PUT', body: payload });
    } else {
      await api('/admin/genres', { method: 'POST', body: payload });
    }
    els.genreDialog.close();
    toast(id ? 'Жанр обновлён' : 'Жанр добавлен');
    await loadGenres();
    await loadBooks();
  } catch (error) {
    els.genreError.textContent = error.message;
  }
}

async function handleBookActions(event) {
  const edit = event.target.closest('[data-edit-book]');
  if (edit) {
    const book = state.books.find((entry) => entry.id === Number(edit.dataset.editBook));
    if (book) {
      openBookDialog(book);
    }
    return;
  }

  const del = event.target.closest('[data-del-book]');
  if (!del) {
    return;
  }
  const book = state.books.find((entry) => entry.id === Number(del.dataset.delBook));
  if (!book || !confirm(`Удалить книгу «${book.title}»?`)) {
    return;
  }

  try {
    await api('/admin/books/' + book.id, { method: 'DELETE' });
    toast('Книга удалена');
    await loadBooks();
  } catch (error) {
    toast(error.message);
  }
}

async function handleGenreActions(event) {
  const edit = event.target.closest('[data-edit-genre]');
  if (edit) {
    const genre = state.genres.find((entry) => entry.id === Number(edit.dataset.editGenre));
    if (genre) {
      openGenreDialog(genre);
    }
    return;
  }

  const del = event.target.closest('[data-del-genre]');
  if (!del) {
    return;
  }
  const genre = state.genres.find((entry) => entry.id === Number(del.dataset.delGenre));
  if (!genre || !confirm(`Удалить жанр «${genre.name}»?`)) {
    return;
  }

  try {
    await api('/admin/genres/' + genre.id, { method: 'DELETE' });
    toast('Жанр удалён');
    await loadGenres();
    await loadBooks();
  } catch (error) {
    toast(error.message);
  }
}
