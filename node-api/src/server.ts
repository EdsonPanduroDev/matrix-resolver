import express from "express";
import { processMatrix } from "./controllers/matrixController";
import { serviceAuth } from "./middlewares/serviceAuth";

const app = express();

app.use(express.json());

app.get("/", (_req, res) => {
  res.json({
    message: "Node.js API funcionando correctamente",
  });
});

app.post("/statistics", serviceAuth, processMatrix);

export default app;
