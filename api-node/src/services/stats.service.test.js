const { computeStats } = require('./stats.service');

describe('computeStats', () => {
  test('calcula agregados y diagonalidad', () => {
    const stats = computeStats({
      Q: [[1, 0], [0, 1]],
      R: [[2, 3], [0, 4]],
    });

    expect(stats.max).toBe(4);
    expect(stats.min).toBe(0);
    expect(stats.sum).toBe(11);
    expect(stats.average).toBeCloseTo(1.375);
    expect(stats.isDiagonal.Q).toBe(true);
    expect(stats.isDiagonal.R).toBe(false);
  });

  test('rechaza payload inválido', () => {
    expect(() => computeStats(null)).toThrow();
  });
});
