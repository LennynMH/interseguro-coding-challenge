# Coding Challenge Interseguro

Solución al desafío técnico: **dos APIs REST** + frontend, con factorización **QR**, estadísticas, **JWT**, **Docker** y despliegue en la nube (**Render** / **GCP Cloud Run**).

## Arquitectura

```text
Cliente / Frontend
        │  JWT + POST /api/matrix
        ▼
┌─────────────────────┐     HTTP      ┌──────────────────────┐
│  api-go (Fiber)     │ ───────────► │  api-node (Express)  │
│  Validar + QR (Q,R) │              │  max, min, avg, sum  │
│  Orquesta Node      │ ◄─────────── │  ¿diagonal?          │
└─────────────────────┘   estadísticas └──────────────────────┘
```

| Componente | Stack | Responsabilidad |
|---|---|---|
| `api-go` | Go + Fiber + gonum | Matriz → factorización QR; llama a Node; responde `{ Q, R, stats }` |
| `api-node` | Node.js + Express | Estadísticas sobre Q y R |
| `frontend` | Vite | Login JWT + envío de matriz + visualización de resultados |

**Decisión de dominio:** se implementa **factorización QR** (no rotación 90°), alineada a la funcionalidad requerida del enunciado y a las estadísticas sobre matrices Q/R.

---

## Requisitos

| Herramienta | Versión sugerida |
|---|---|
| Go | 1.22+ |
| Node.js + npm | 20+ |
| Docker Desktop + Compose | 24+ |
| gcloud CLI | Solo si despliegas en GCP |

---

## Endpoints

| Servicio | Método | Ruta | Auth |
|---|---|---|---|
| Go / Node | `GET` | `/health` | No |
| Go / Node | `POST` | `/api/auth/login` | No |
| Go | `POST` | `/api/matrix` | Bearer JWT |
| Node | `POST` | `/api/stats` | Bearer JWT |

**Credenciales demo:** `demo` / `demo123`  
(configurables con `AUTH_USER` / `AUTH_PASSWORD`)

### Ejemplo de respuesta (`POST /api/matrix`)

```json
{
  "Q": [[...]],
  "R": [[...]],
  "stats": {
    "max": 0,
    "min": 0,
    "average": 0,
    "sum": 0,
    "isDiagonal": { "Q": false, "R": true }
  }
}
```

---

## Ejecutar en local (sin Docker)

Abre **tres terminales**:

```powershell
# Terminal 1 — API Node  → http://localhost:3001
cd api-node
npm install
npm run dev

# Terminal 2 — API Go    → http://localhost:3000
cd api-go
go mod tidy
go run ./cmd/api

# Terminal 3 — Frontend  → http://localhost:5173
cd frontend
npm install
npm run dev
```

### Probar la API (PowerShell)

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:3000/api/auth/login `
  -ContentType 'application/json' -Body '{"username":"demo","password":"demo123"}'

$headers = @{ Authorization = "Bearer $($login.access_token)" }
$body = '{"matrix":[[12,-51,4],[6,167,-68],[-4,24,-41]]}'
Invoke-RestMethod -Method Post -Uri http://localhost:3000/api/matrix `
  -Headers $headers -ContentType 'application/json' -Body $body
```

---

## Ejecutar con Docker Compose

Desde la raíz del repositorio (Docker Desktop encendido):

```powershell
docker compose up --build

# Segundo plano
docker compose up --build -d

# Logs / detener
docker compose logs -f
docker compose down
```

| Servicio | URL |
|---|---|
| API Go | http://localhost:3100 |
| API Node | http://localhost:3101 |
| Frontend | http://localhost:5173 |

> En Compose los puertos del host son `3100` / `3101` para evitar conflictos con otros contenedores en `3000` / `3001`.  
> Sin Docker, las APIs usan `3000` / `3001`.

---

## Tests

```powershell
cd api-go
go test ./...

cd ../api-node
npm test
```

---

## Variables de entorno

| Variable | Default | Servicios | Descripción |
|---|---|---|---|
| `PORT` | `3000` / `3001` | Go / Node | Puerto HTTP (en Render lo asigna la plataforma) |
| `NODE_API_URL` | `http://localhost:3001` | Go | URL base de api-node |
| `JWT_SECRET` | `interseguro-dev-secret` | Go + Node | **Debe ser el mismo** en ambas APIs |
| `JWT_EXPIRES_IN` | `2h` | Go + Node | Expiración del token (opcional) |
| `AUTH_USER` | `demo` | Go + Node | Usuario de login |
| `AUTH_PASSWORD` | `demo123` | Go + Node | Password de login |
| `VITE_API_GO_URL` | `http://localhost:3000` | Frontend (build) | URL pública de api-go |

Plantillas: `api-go/.env.example`, `api-node/.env.example`, `frontend/.env.example`.

---

## Despliegue en Render (recomendado con GitHub)

Archivo: `render.yaml` (Blueprint).

1. Publica este repositorio en GitHub.
2. En [Render](https://render.com) → **New** → **Blueprint** → selecciona el repo.
3. Completa las variables con `sync: false`:

| Variable | Servicio | Valor |
|---|---|---|
| `JWT_SECRET` | api-go y api-node | Secreto compartido (mismo en ambos) |
| `AUTH_PASSWORD` | api-go y api-node | Ej. `demo123` |
| `AUTH_USER` | — | Ya viene como `demo` en el Blueprint |
| `NODE_API_URL` | api-go | URL pública de api-node (`https://….onrender.com`) |
| `VITE_API_GO_URL` | frontend | URL pública de api-go (`https://….onrender.com`) |

### Cómo obtener `NODE_API_URL` y `VITE_API_GO_URL`

1. Despliega **api-node** → copia su URL → configúrala como `NODE_API_URL` en **api-go**.
2. Despliega / actualiza **api-go** → copia su URL → configúrala como `VITE_API_GO_URL` en el **frontend**.
3. Haz **redeploy** del frontend (Vite embebe la URL en el build).

`JWT_EXPIRES_IN` es opcional (default `2h` en código).

---

## Despliegue en GCP (Cloud Run + Cloud Build)

Archivos: `cloudbuild.yaml` (los 3 servicios) y `api-*/cloudbuild.yaml` / `frontend/cloudbuild.yaml` (por componente).

### Una sola vez (proyecto)

```powershell
gcloud config set project TU_PROJECT_ID
gcloud config set run/region us-central1

gcloud services enable `
  cloudbuild.googleapis.com `
  run.googleapis.com `
  artifactregistry.googleapis.com
```

Otorga a la service account de Cloud Build / Compute roles de Cloud Run, Artifact Registry, Storage y Logging (según tu proyecto).

### Deploy de los 3 servicios

```powershell
gcloud builds submit --config=cloudbuild.yaml `
  --substitutions="_REGION=us-central1,_JWT_SECRET=mi-secreto,_AUTH_PASSWORD=demo123,_AUTH_USER=demo"
```

> En PowerShell, las substitutions deben ir **entre comillas**.

### Deploy por componente

```powershell
# Node
gcloud builds submit ./api-node --config=api-node/cloudbuild.yaml `
  --substitutions="_REGION=us-central1,_JWT_SECRET=mi-secreto,_AUTH_PASSWORD=demo123"

# Go (requiere URL de Node)
gcloud builds submit ./api-go --config=api-go/cloudbuild.yaml `
  --substitutions="_REGION=us-central1,_NODE_API_URL=https://SERVICE-NODE.run.app,_JWT_SECRET=mi-secreto,_AUTH_PASSWORD=demo123"

# Frontend (requiere URL de Go)
gcloud builds submit ./frontend --config=frontend/cloudbuild.yaml `
  --substitutions="_REGION=us-central1,_VITE_API_GO_URL=https://SERVICE-GO.run.app"
```

Artefactos GCP involucrados: **Cloud Build**, **Artifact Registry**, **Cloud Run** y **Cloud Storage** (staging del source en `builds submit`).

---

## Estructura del repositorio

```text
Interseguro/
├── api-go/                 # Fiber: QR + JWT + orquestación
├── api-node/               # Express: estadísticas + JWT
├── frontend/               # Vite UI
├── cloudbuild.yaml         # Deploy conjunto → Cloud Run
├── docker-compose.yml      # Entorno local contenerizado
├── render.yaml             # Blueprint Render
└── README.md
```

---

## Cumplimiento del challenge

| Requisito | Estado |
|---|---|
| API Go (Fiber) + API Node (Express) | Sí |
| Comunicación HTTP entre APIs | Sí |
| Factorización QR + estadísticas | Sí |
| Docker | Sí |
| Despliegue en la nube | Sí (Render / GCP) |
| Tests unitarios e integración | Sí |
| JWT | Sí |
| Frontend | Sí |
