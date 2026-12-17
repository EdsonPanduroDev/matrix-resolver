import {
  calculateStatistics,
  isDiagonalMatrix,
  processMatrices,
  validateMatrix,
} from "./matrixService";

describe("validateMatrix", () => {
  test("debe aceptar una matriz válida", () => {
    expect(() =>
      validateMatrix([
        [1, 2],
        [3, 4],
      ]),
    ).not.toThrow();
  });

  test("debe rechazar una matriz vacía", () => {
    expect(() => validateMatrix([])).toThrow();
  });

  test("debe rechazar una matriz irregular", () => {
    expect(() => validateMatrix([[1, 2], [3]])).toThrow();
  });

  test("debe rechazar valores no numéricos", () => {
    expect(() => validateMatrix([[1, NaN]])).toThrow();
  });
});

describe("calculateStatistics", () => {
  test("debe calcular correctamente las estadísticas", () => {
    const result = calculateStatistics([
      [1, 2],
      [3, 4],
    ]);

    expect(result).toEqual({
      maximum: 4,
      minimum: 1,
      average: 2.5,
      sum: 10,
      isDiagonal: false,
    });
  });
});

describe("isDiagonalMatrix", () => {
  test("debe identificar una matriz diagonal", () => {
    expect(
      isDiagonalMatrix([
        [2, 0],
        [0, 3],
      ]),
    ).toBe(true);
  });

  test("debe rechazar una matriz no diagonal", () => {
    expect(
      isDiagonalMatrix([
        [2, 1],
        [0, 3],
      ]),
    ).toBe(false);
  });

  test("debe rechazar matrices no cuadradas", () => {
    expect(
      isDiagonalMatrix([
        [1, 0, 0],
        [0, 1, 0],
      ]),
    ).toBe(false);
  });
});

describe("processMatrices", () => {
  test("debe procesar Q y R correctamente", () => {
    const result = processMatrices(
      [
        [1, 0],
        [0, 1],
      ],
      [
        [2, 3],
        [0, 4],
      ],
    );

    expect(result.q_statistics.isDiagonal).toBe(true);
    expect(result.r_statistics.isDiagonal).toBe(false);
    expect(result.q_statistics.sum).toBe(2);
    expect(result.r_statistics.sum).toBe(9);
  });
});
