import './style.css';
import { login, processMatrix } from './api.js';

const DEFAULT_MATRIX = `[[12, -51, 4],
[6, 167, -68],
[-4, 24, -41]]`;

const app = document.querySelector('#app');

app.innerHTML = `
  <div class="page">
    <header class="brand">
      <p class="brand__name">Interseguro</p>
      <h1>Factorización QR y estadísticas</h1>
      <p class="lead">
        Flujo protegido con JWT: primero obtienes acceso, luego envías la matriz
        a la API Go (QR) y recibes estadísticas calculadas por Node.
      </p>
    </header>

    <ol class="steps" aria-label="Pasos del flujo">
      <li class="steps__item steps__item--active" data-step="1">
        <span class="steps__num">1</span>
        <span class="steps__text">Generar acceso (JWT)</span>
      </li>
      <li class="steps__item" data-step="2">
        <span class="steps__num">2</span>
        <span class="steps__text">Ingresar matriz</span>
      </li>
      <li class="steps__item" data-step="3">
        <span class="steps__num">3</span>
        <span class="steps__text">Ver resultado</span>
      </li>
    </ol>

    <main class="layout">
      <section class="panel panel--auth" aria-labelledby="auth-title">
        <p class="panel__eyebrow">Paso 1 · Obligatorio</p>
        <h2 id="auth-title">Generar acceso</h2>
        <p class="panel__detail">
          Las APIs exigen un token JWT. Sin este paso no puedes calcular QR ni ver estadísticas.
          Credenciales demo: <code>demo</code> / <code>demo123</code>.
        </p>
        <form id="login-form" class="form">
          <label>
            Usuario
            <input id="username" name="username" value="demo" autocomplete="username" />
          </label>
          <label>
            Contraseña
            <input id="password" name="password" type="password" value="demo123" autocomplete="current-password" />
          </label>
          <div class="btn-row">
            <button type="submit" class="btn btn--primary" id="login-btn">Obtener token JWT</button>
            <button type="button" class="btn btn--ghost" id="logout-btn" hidden>Cerrar sesión</button>
          </div>
        </form>
        <p id="auth-status" class="status" role="status"></p>
      </section>

      <section id="matrix-panel" class="panel is-locked" aria-labelledby="matrix-title" hidden>
        <p class="panel__eyebrow">Paso 2</p>
        <h2 id="matrix-title">Matriz de entrada</h2>
        <p class="panel__detail">
          Ingresa un arreglo de arreglos numéricos (matriz rectangular).
          Ejemplo: 3×3. La API Go devolverá las matrices <strong>Q</strong> y <strong>R</strong>.
        </p>
        <form id="matrix-form" class="form">
          <label>
            Matriz en formato JSON
            <textarea id="matrix" rows="8" spellcheck="false">${DEFAULT_MATRIX}</textarea>
          </label>
          <button type="submit" class="btn btn--primary" id="run-btn">Calcular QR + estadísticas</button>
        </form>
        <p id="matrix-status" class="status" role="status"></p>
      </section>

      <section id="result-panel" class="panel panel--wide is-locked" aria-labelledby="result-title" hidden>
        <p class="panel__eyebrow">Paso 3</p>
        <h2 id="result-title">Resultado</h2>
        <p class="panel__detail">
          Respuesta unificada: factorización QR (Go) y estadísticas agregadas (Node)
          sobre todos los valores de Q y R.
        </p>
        <div id="result-empty" class="result-empty">
          Aún no hay cálculo. Envía una matriz en el paso 2.
        </div>
        <div id="result-content" class="result-content" hidden>
          <div class="stats" id="stats-grid"></div>
          <div class="result-blocks">
            <article>
              <h3>Matriz Q</h3>
              <pre id="result-q" class="result"></pre>
            </article>
            <article>
              <h3>Matriz R</h3>
              <pre id="result-r" class="result"></pre>
            </article>
          </div>
          <details class="raw-details">
            <summary>Ver JSON completo</summary>
            <pre id="result-raw" class="result"></pre>
          </details>
        </div>
      </section>
    </main>
  </div>
`;

const authStatus = document.querySelector('#auth-status');
const matrixStatus = document.querySelector('#matrix-status');
const matrixPanel = document.querySelector('#matrix-panel');
const resultPanel = document.querySelector('#result-panel');
const resultEmpty = document.querySelector('#result-empty');
const resultContent = document.querySelector('#result-content');
const statsGrid = document.querySelector('#stats-grid');
const resultQ = document.querySelector('#result-q');
const resultR = document.querySelector('#result-r');
const resultRaw = document.querySelector('#result-raw');
const logoutBtn = document.querySelector('#logout-btn');
const loginBtn = document.querySelector('#login-btn');
const stepItems = document.querySelectorAll('.steps__item');

let token = sessionStorage.getItem('access_token') || '';

function setStep(active) {
  stepItems.forEach((el) => {
    const n = Number(el.dataset.step);
    el.classList.toggle('steps__item--active', n === active);
    el.classList.toggle('steps__item--done', n < active);
  });
}

function truncateToken(value) {
  if (!value || value.length < 24) return value || '';
  return `${value.slice(0, 12)}…${value.slice(-8)}`;
}

function unlockWorkspace(message) {
  matrixPanel.hidden = false;
  resultPanel.hidden = false;
  matrixPanel.classList.remove('is-locked');
  resultPanel.classList.remove('is-locked');
  logoutBtn.hidden = false;
  loginBtn.textContent = 'Renovar token JWT';
  authStatus.textContent = message;
  authStatus.classList.remove('status--error');
  setStep(2);
}

function lockWorkspace(message) {
  token = '';
  sessionStorage.removeItem('access_token');
  matrixPanel.hidden = true;
  resultPanel.hidden = true;
  matrixPanel.classList.add('is-locked');
  resultPanel.classList.add('is-locked');
  logoutBtn.hidden = true;
  loginBtn.textContent = 'Obtener token JWT';
  matrixStatus.textContent = '';
  resultEmpty.hidden = false;
  resultContent.hidden = true;
  authStatus.textContent = message || '';
  setStep(1);
}

function renderResult(data) {
  const { stats = {}, Q = [], R = [] } = data;
  const diagonal = stats.isDiagonal || {};

  statsGrid.innerHTML = `
    <div class="stat"><span>Máximo</span><strong>${fmt(stats.max)}</strong></div>
    <div class="stat"><span>Mínimo</span><strong>${fmt(stats.min)}</strong></div>
    <div class="stat"><span>Promedio</span><strong>${fmt(stats.average)}</strong></div>
    <div class="stat"><span>Suma</span><strong>${fmt(stats.sum)}</strong></div>
    <div class="stat"><span>Q diagonal</span><strong>${diagonal.Q ? 'Sí' : 'No'}</strong></div>
    <div class="stat"><span>R diagonal</span><strong>${diagonal.R ? 'Sí' : 'No'}</strong></div>
  `;

  resultQ.textContent = JSON.stringify(Q, null, 2);
  resultR.textContent = JSON.stringify(R, null, 2);
  resultRaw.textContent = JSON.stringify(data, null, 2);
  resultEmpty.hidden = true;
  resultContent.hidden = false;
  setStep(3);
}

function fmt(n) {
  if (typeof n !== 'number' || Number.isNaN(n)) return '—';
  return Number.isInteger(n) ? String(n) : n.toFixed(4);
}

if (token) {
  unlockWorkspace(`Sesión activa. Token: ${truncateToken(token)}`);
}

document.querySelector('#login-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  authStatus.classList.remove('status--error');
  authStatus.textContent = 'Generando acceso...';
  try {
    const data = await login(
      document.querySelector('#username').value,
      document.querySelector('#password').value,
    );
    token = data.access_token;
    sessionStorage.setItem('access_token', token);
    unlockWorkspace(`Acceso listo. Token JWT: ${truncateToken(token)}. Continúa con el paso 2.`);
  } catch (err) {
    lockWorkspace(err.message);
    authStatus.classList.add('status--error');
  }
});

logoutBtn.addEventListener('click', () => {
  lockWorkspace('Sesión cerrada. Genera un nuevo acceso para continuar.');
});

document.querySelector('#matrix-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  if (!token) {
    lockWorkspace('Necesitas un token JWT. Completa el paso 1.');
    authStatus.classList.add('status--error');
    return;
  }

  matrixStatus.classList.remove('status--error');
  matrixStatus.textContent = 'Procesando en API Go → API Node...';

  try {
    const matrix = JSON.parse(document.querySelector('#matrix').value);
    if (!Array.isArray(matrix)) {
      throw new Error('La matriz debe ser un array de arrays');
    }
    const data = await processMatrix(matrix, token);
    renderResult(data);
    matrixStatus.textContent = 'Cálculo completado.';
  } catch (err) {
    matrixStatus.textContent = err.message;
    matrixStatus.classList.add('status--error');
    resultEmpty.hidden = false;
    resultEmpty.textContent = err.message;
    resultContent.hidden = true;
  }
});
