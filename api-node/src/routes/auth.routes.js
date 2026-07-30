const express = require('express');
const { signToken } = require('../middleware/auth');

const router = express.Router();

/**
 * Login demo para el challenge.
 * Credenciales por defecto: demo / demo123 (o AUTH_USER / AUTH_PASSWORD).
 */
router.post('/api/auth/login', (req, res) => {
  const { username, password } = req.body || {};
  const expectedUser = process.env.AUTH_USER || 'demo';
  const expectedPass = process.env.AUTH_PASSWORD || 'demo123';

  if (username !== expectedUser || password !== expectedPass) {
    return res.status(401).json({ error: 'Credenciales inválidas' });
  }

  const token = signToken({ sub: username, role: 'user' });
  return res.json({ access_token: token, token_type: 'Bearer' });
});

module.exports = router;
