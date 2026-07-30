const EPSILON = 1e-8;

/**
 * Valida que el cuerpo contenga un mapa de matrices rectangulares.
 * @param {Record<string, number[][]>} matrices
 */
function validateMatrices(matrices) {
  if (!matrices || typeof matrices !== 'object' || Array.isArray(matrices)) {
    throw new Error('Se espera { "matrices": { "Q": [[...]], "R": [[...]] } }');
  }

  const names = Object.keys(matrices);
  if (names.length === 0) {
    throw new Error('Debe enviarse al menos una matriz');
  }

  for (const name of names) {
    validateMatrix(matrices[name], name);
  }
}

/**
 * @param {number[][]} matrix
 * @param {string} name
 */
function validateMatrix(matrix, name) {
  if (!Array.isArray(matrix) || matrix.length === 0) {
    throw new Error(`La matriz ${name} no puede estar vacía`);
  }

  const cols = matrix[0]?.length;
  if (!cols) {
    throw new Error(`La matriz ${name} debe tener al menos una columna`);
  }

  for (let i = 0; i < matrix.length; i++) {
    const row = matrix[i];
    if (!Array.isArray(row) || row.length !== cols) {
      throw new Error(`La matriz ${name} debe ser rectangular`);
    }
    for (let j = 0; j < row.length; j++) {
      if (typeof row[j] !== 'number' || Number.isNaN(row[j]) || !Number.isFinite(row[j])) {
        throw new Error(`Valor inválido en ${name}[${i}][${j}]`);
      }
    }
  }
}

/**
 * @param {number[][]} matrix
 * @returns {number[]}
 */
function flatten(matrix) {
  return matrix.flat();
}

/**
 * Una matriz es diagonal si todos los elementos fuera de la diagonal principal son ~0.
 * @param {number[][]} matrix
 * @param {number} [epsilon]
 */
function isDiagonal(matrix, epsilon = EPSILON) {
  const rows = matrix.length;
  const cols = matrix[0].length;

  for (let i = 0; i < rows; i++) {
    for (let j = 0; j < cols; j++) {
      if (i !== j && Math.abs(matrix[i][j]) > epsilon) {
        return false;
      }
    }
  }
  return true;
}

module.exports = {
  EPSILON,
  validateMatrices,
  flatten,
  isDiagonal,
};
