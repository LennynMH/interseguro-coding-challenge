const { validateMatrices, flatten, isDiagonal } = require('../domain/matrix');

/**
 * Calcula estadísticas sobre todas las matrices recibidas.
 * @param {Record<string, number[][]>} matrices
 */
function computeStats(matrices) {
  validateMatrices(matrices);

  const values = [];
  const diagonalFlags = {};

  for (const [name, matrix] of Object.entries(matrices)) {
    values.push(...flatten(matrix));
    diagonalFlags[name] = isDiagonal(matrix);
  }

  if (values.length === 0) {
    throw new Error('No hay valores para calcular estadísticas');
  }

  const sum = values.reduce((acc, n) => acc + n, 0);
  const max = Math.max(...values);
  const min = Math.min(...values);
  const average = sum / values.length;

  return {
    max,
    min,
    average,
    sum,
    isDiagonal: diagonalFlags,
  };
}

module.exports = {
  computeStats,
};
