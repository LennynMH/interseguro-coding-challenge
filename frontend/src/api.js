const API_GO = import.meta.env.VITE_API_GO_URL || 'http://localhost:3000';

async function parseError(res) {
  let message = `Error HTTP ${res.status}`;
  try {
    const data = await res.json();
    if (data?.error) message = data.error;
  } catch {
    // ignore
  }
  return new Error(message);
}

export async function login(username, password) {
  const res = await fetch(`${API_GO}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) throw await parseError(res);
  return res.json();
}

export async function processMatrix(matrix, token) {
  const res = await fetch(`${API_GO}/api/matrix`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ matrix }),
  });
  if (!res.ok) throw await parseError(res);
  return res.json();
}
