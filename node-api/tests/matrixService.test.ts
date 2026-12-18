import { describe, expect, it } from "@jest/globals";
import { calculateStatistics } from "../src/services/matrixService";

describe("calculateStatistics", () => {
  it("calcula las estadísticas de una matriz válida", () => {
    const result = calculateStatistics([
      [1, 0],
      [0, 3],
    ]);

    expect(result).toEqual({
      maximum: 3,
      minimum: 0,
      average: 1,
      sum: 4,
      isDiagonal: true,
    });
  });

  it("rechaza una matriz no rectangular", () => {
    expect(() => calculateStatistics([[1, 2], [3]])).toThrow(
      "La matriz debe ser rectangular",
    );
  });
});
