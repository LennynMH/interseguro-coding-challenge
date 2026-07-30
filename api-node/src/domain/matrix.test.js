const { validateMatrices, flatten, isDiagonal } = require('./matrix');

describe('domain/matrix', () => {
  test('validateMatrices acepta Q y R válidas', () => {
    expect(() =>
      validateMatrices({
        Q: [[1, 0], [0, 1]],
        R: [[2, 3], [0, 4]],
      }),
    ).not.toThrow();
  });

  test('validateMatrices rechaza vacío', () => {
    expect(() => validateMatrices({})).toThrow(/al menos una matriz/);
  });

  test('validateMatrices rechaza no rectangular', () => {
    expect(() => validateMatrices({ Q: [[1, 2], [3]] })).toThrow(/rectangular/);
  });

  test('flatten concatena valores', () => {
    expect(flatten([[1, 2], [3, 4]])).toEqual([1, 2, 3, 4]);
  });

  test('isDiagonal true para identidad', () => {
    expect(isDiagonal([[1, 0], [0, 1]])).toBe(true);
  });

  test('isDiagonal false si hay fuera de diagonal', () => {
    expect(isDiagonal([[1, 2], [0, 1]])).toBe(false);
  });

  test('isDiagonal tolera ruido numérico pequeño', () => {
    expect(isDiagonal([[1, 1e-10], [0, 1]])).toBe(true);
  });
});
