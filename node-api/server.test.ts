import { describe, expect, test } from "@jest/globals";
import request from "supertest";
import app from "./src/server";

describe("POST /statistics", () => {
  test("debe calcular estadísticas correctamente", async () => {
    const response = await request(app)
      .post("/statistics")
      .send({
        q: [
          [1, 0],
          [0, 1],
        ],
        r: [
          [2, 3],
          [0, 4],
        ],
      });

    expect(response.status).toBe(200);

    expect(response.body.results.q_statistics.isDiagonal).toBe(true);

    expect(response.body.results.r_statistics.isDiagonal).toBe(false);

    expect(response.body.results.r_statistics.sum).toBe(9);
  });

  test("debe rechazar matrices faltantes", async () => {
    const response = await request(app).post("/statistics").send({});

    expect(response.status).toBe(400);
  });

  test("debe rechazar matrices irregulares", async () => {
    const response = await request(app)
      .post("/statistics")
      .send({
        q: [[1, 2], [3]],
        r: [
          [1, 0],
          [0, 1],
        ],
      });

    expect(response.status).toBe(400);
  });
});
