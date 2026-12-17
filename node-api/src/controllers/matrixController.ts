import { Request, Response } from "express";
import { Matrix, processMatrices } from "../services/matrixService";

interface MatrixRequest {
  q: Matrix;
  r: Matrix;
}

export function processMatrix(req: Request, res: Response): Response {
  try {
    const { q, r } = req.body as MatrixRequest;

    if (!q || !r) {
      return res.status(400).json({
        error: "Se requieren las matrices q y r",
      });
    }

    const results = processMatrices(q, r);

    return res.status(200).json({
      message: "Estadísticas calculadas correctamente",
      results,
    });
  } catch (error) {
    const message = error instanceof Error ? error.message : "Error interno";

    return res.status(400).json({ error: message });
  }
}
