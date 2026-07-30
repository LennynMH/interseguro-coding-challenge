const express = require('express');
const cors = require('cors');
const statsRoutes = require('./routes/stats.routes');
const authRoutes = require('./routes/auth.routes');
const { jwtMiddleware } = require('./middleware/auth');

function createApp() {
  const app = express();

  app.use(cors());
  app.use(express.json({ limit: '2mb' }));

  app.use(authRoutes);
  app.get('/health', (_req, res) => {
    res.json({ status: 'ok', service: 'api-node' });
  });

  app.use('/api/stats', jwtMiddleware, statsRoutes);

  app.use((err, _req, res, _next) => {
    if (err instanceof SyntaxError && 'body' in err) {
      return res.status(400).json({ error: 'JSON inválido' });
    }
    console.error(err);
    return res.status(500).json({ error: 'Error interno del servidor' });
  });

  return app;
}

module.exports = { createApp };
