export type Matrix = number[][];

export interface MatrixStatistics {
  maximum: number;
  minimum: number;
  average: number;
  sum: number;
  isDiagonal: boolean;
}

export function validateMatrix(matrix: Matrix): void {
  if (!Array.isArray(matrix) || matrix.length === 0) {
    throw new Error("La matriz no puede estar vacía");
  }

  const columns = matrix[0]?.length;
  if (!columns) {
    throw new Error("La matriz debe tener al menos una columna");
  }

  for (const row of matrix) {
    if (!Array.isArray(row) || row.length !== columns) {
      throw new Error("La matriz debe ser rectangular");
    }

    for (const value of row) {
      if (typeof value !== "number" || !Number.isFinite(value)) {
        throw new Error("La matriz contiene valores no válidos");
      }
    }
  }
}

export function isDiagonalMatrix(matrix: Matrix): boolean {
  const rows = matrix.length;
  const columns = matrix[0].length;

  if (rows !== columns) {
    return false;
  }

  const epsilon = 1e-10;

  for (let i = 0; i < rows; i++) {
    for (let j = 0; j < columns; j++) {
      if (i !== j && Math.abs(matrix[i][j]) > epsilon) {
        return false;
      }
    }
  }

  return true;
}

export function calculateStatistics(matrix: Matrix): MatrixStatistics {
  validateMatrix(matrix);

  const values = matrix.flat();

  const sum = values.reduce((acc, value) => acc + value, 0);

  return {
    maximum: Math.max(...values),
    minimum: Math.min(...values),
    average: sum / values.length,
    sum,
    isDiagonal: isDiagonalMatrix(matrix),
  };
}

export function processMatrices(q: Matrix, r: Matrix) {
  return {
    q_statistics: calculateStatistics(q),
    r_statistics: calculateStatistics(r),
  };
}
