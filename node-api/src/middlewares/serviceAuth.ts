import { timingSafeEqual } from "crypto";
import { NextFunction, Request, Response } from "express";

export function serviceAuth(req: Request, res: Response, next: NextFunction) {
  const expectedToken = process.env.NODE_SERVICE_TOKEN;
  const receivedToken = req.header("X-Service-Token");

  if (!expectedToken) {
    res.status(500).json({
      error: "Servicio no configurado correctamente",
    });
    return;
  }

  if (!receivedToken) {
    res.status(401).json({
      error: "Credencial de servicio requerida",
    });
    return;
  }

  const expectedBuffer = Buffer.from(expectedToken);
  const receivedBuffer = Buffer.from(receivedToken);

  if (
    expectedBuffer.length !== receivedBuffer.length ||
    !timingSafeEqual(expectedBuffer, receivedBuffer)
  ) {
    res.status(401).json({
      error: "Credencial de servicio inválida",
    });
    return;
  }

  next();
}
