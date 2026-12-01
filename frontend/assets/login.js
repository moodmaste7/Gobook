const form = document.getElementById('authForm');
const formError = document.getElementById('formError');
const loginInput = document.getElementById('login');
const submitBtn = document.getElementById('submitBtn');
const passwordInput = document.getElementById('password');
const tabs = document.querySelectorAll('.tab');

let mode = 'login';

tabs.forEach((tab) => {
  tab.addEventListener('click', () => setMode(tab.dataset.mode));
});

function setMode(next) {
  mode = next;
  tabs.forEach((tab) => tab.classList.toggle('active', tab.dataset.mode === next));
  submitBtn.textContent = next === 'register' ? 'Зарегистрироваться' : 'Войти';
  passwordInput.autocomplete = next === 'register' ? 'new-password' : 'current-password';
  formError.textContent = '';
}

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  formError.textContent = '';

  const login = loginInput.value.trim();
  const password = passwordInput.value;

  if (!login || !password) {
    formError.textContent = 'Заполните логин и пароль';
    return;
  }
  if (login.length < 3) {
    formError.textContent = 'Логин должен быть не короче 3 символов';
    return;
  }
  if (mode === 'register' && password.length < 6) {
    formError.textContent = 'Пароль должен быть не короче 6 символов';
    return;
  }

  submitBtn.disabled = true;
  try {
    const user = await api('/auth/' + mode, { method: 'POST', body: { login, password } });
    window.location.href = user.role === 'admin' ? '/admin.html' : '/';
  } catch (error) {
    formError.textContent = error.message;
    submitBtn.disabled = false;
  }
});

// Если пользователь уже вошёл, сразу уводим его в нужный раздел.
api('/auth/me')
  .then((user) => {
    window.location.href = user.role === 'admin' ? '/admin.html' : '/';
  })
  .catch(() => {
    // Не авторизован — остаёмся на странице входа.
  });
