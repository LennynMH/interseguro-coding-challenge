const request = require('supertest');
const jwt = require('jsonwebtoken');
const { createApp } = require('../app');
const { getSecret } = require('../middleware/auth');

describe('API stats (integración)', () => {
  const app = createApp();
  const token = jwt.sign({ sub: 'demo' }, getSecret(), { expiresIn: '1h' });

  test('GET /health', async () => {
    const res = await request(app).get('/health');
    expect(res.status).toBe(200);
    expect(res.body.service).toBe('api-node');
  });

  test('POST /api/stats sin token → 401', async () => {
    const res = await request(app)
      .post('/api/stats')
      .send({ matrices: { Q: [[1]], R: [[1]] } });
    expect(res.status).toBe(401);
  });

  test('POST /api/stats con token → 200', async () => {
    const res = await request(app)
      .post('/api/stats')
      .set('Authorization', `Bearer ${token}`)
      .send({
        matrices: {
          Q: [[1, 0], [0, 1]],
          R: [[2, 3], [0, 4]],
        },
      });

    expect(res.status).toBe(200);
    expect(res.body.max).toBe(4);
    expect(res.body.isDiagonal.Q).toBe(true);
  });

  test('POST /api/auth/login', async () => {
    const res = await request(app)
      .post('/api/auth/login')
      .send({ username: 'demo', password: 'demo123' });
    expect(res.status).toBe(200);
    expect(res.body.access_token).toBeTruthy();
  });
});
