const jwt = require('jsonwebtoken');

function getSecret() {
  return process.env.JWT_SECRET || 'interseguro-dev-secret';
}

function jwtMiddleware(req, res, next) {
  const header = req.headers.authorization || '';
  const [scheme, token] = header.split(' ');

  if (scheme !== 'Bearer' || !token) {
    return res.status(401).json({ error: 'Token JWT requerido' });
  }

  try {
    req.user = jwt.verify(token, getSecret());
    return next();
  } catch {
    return res.status(401).json({ error: 'Token JWT inválido o expirado' });
  }
}

function signToken(payload, options = {}) {
  return jwt.sign(payload, getSecret(), {
    expiresIn: process.env.JWT_EXPIRES_IN || '2h',
    ...options,
  });
}

module.exports = {
  jwtMiddleware,
  signToken,
  getSecret,
};
