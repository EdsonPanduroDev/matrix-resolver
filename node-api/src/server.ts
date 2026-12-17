import express from "express";
import { processMatrix } from "./controllers/matrixController";

const app = express();

app.use(express.json());

app.get("/", (_req, res) => {
  res.json({
    message: "Node.js API funcionando correctamente",
  });
});

app.post("/statistics", processMatrix);

export default app;
