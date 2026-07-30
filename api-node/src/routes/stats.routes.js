const express = require('express');
const { computeStats } = require('../services/stats.service');

const router = express.Router();

router.post('/', (req, res) => {
  try {
    const { matrices } = req.body || {};
    const stats = computeStats(matrices);
    res.json(stats);
  } catch (err) {
    res.status(400).json({ error: err.message || 'Solicitud inválida' });
  }
});

module.exports = router;
