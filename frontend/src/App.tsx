import { useState } from "react";
import "./App.css";

import MatrixDisplay from "./components/MatrixDisplay";
import StatisticsDashboard from "./components/StatisticsDashboard";

import {
  login,
  logout,
  processMatrix,
  type Matrix,
  type ProcessResponse,
} from "./services/api";

function App() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const [token, setToken] = useState(
    localStorage.getItem("access_token") || "",
  );
  const [refreshToken, setRefreshToken] = useState(
    localStorage.getItem("refresh_token") || "",
  );

  const [matrixInput, setMatrixInput] = useState("1, 2, 3\n4, 5, 6");

  const [result, setResult] = useState<ProcessResponse | null>(null);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function handleLogin(e: React.FormEvent) {
    e.preventDefault();

    setError("");
    setLoading(true);

    try {
      const data = await login(email, password);

      localStorage.setItem("access_token", data.access_token);
      localStorage.setItem("refresh_token", data.refresh_token);

      setToken(data.access_token);
      setRefreshToken(data.refresh_token);
      setPassword("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error al iniciar sesión");
    } finally {
      setLoading(false);
    }
  }

  function parseMatrix(): Matrix {
    const rows = matrixInput
      .trim()
      .split(/\r?\n/)
      .map((row) =>
        row.split(",").map((value) => {
          const trimmed = value.trim();

          if (trimmed === "") {
            throw new Error("La matriz contiene valores vacíos");
          }

          const number = Number(trimmed);

          if (!Number.isFinite(number)) {
            throw new Error("La matriz contiene valores inválidos");
          }

          return number;
        }),
      );

    if (rows.length === 0 || rows[0].length === 0) {
      throw new Error("Ingresa una matriz válida");
    }

    const columns = rows[0].length;

    if (!rows.every((row) => row.length === columns)) {
      throw new Error(
        "Todas las filas deben tener la misma cantidad de columnas",
      );
    }

    return rows;
  }

  async function handleProcess(e: React.FormEvent) {
    e.preventDefault();

    setError("");
    setResult(null);

    try {
      const matrix = parseMatrix();

      setLoading(true);

      const data = await processMatrix(matrix, token);

      setResult(data);
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Error al procesar la matriz";

      setError(message);

      if (message.toLowerCase().includes("token")) {
        handleLogout();
      }
    } finally {
      setLoading(false);
    }
  }

  async function handleLogout() {
    try {
      await logout(refreshToken);
    } catch (err) {
      console.error("Error al cerrar sesión:", err);
    } finally {
      localStorage.removeItem("access_token");
      localStorage.removeItem("refresh_token");

      setToken("");
      setRefreshToken("");
      setPassword("");
      setResult(null);
      setError("");
    }
  }

  if (!token) {
    return (
      <main className="container">
        <section className="login-card">
          <h1>Matrix Processor</h1>

          <p>Inicia sesión para procesar matrices.</p>

          <form onSubmit={handleLogin}>
            <label>Correo electrónico</label>

            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="correo@ejemplo.com"
              required
            />

            <label>Contraseña</label>

            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Tu contraseña"
              required
            />

            <button type="submit" disabled={loading}>
              {loading ? "Ingresando..." : "Iniciar sesión"}
            </button>
          </form>

          {error && <p className="error">{error}</p>}
        </section>
      </main>
    );
  }

  return (
    <main className="container">
      <header className="header">
        <div>
          <h1>Matrix Processor</h1>
          <p>Rotación y factorización QR</p>
        </div>

        <button className="secondary-button" onClick={handleLogout}>
          Cerrar sesión
        </button>
      </header>

      <section className="input-card">
        <h2>Ingresar matriz</h2>

        <p>
          Separa los números con comas y coloca cada fila en una línea
          diferente.
        </p>

        <form onSubmit={handleProcess}>
          <textarea
            value={matrixInput}
            onChange={(e) => setMatrixInput(e.target.value)}
            placeholder={"1, 2, 3\n4, 5, 6"}
            rows={5}
          />

          <button type="submit" disabled={loading}>
            {loading ? "Procesando..." : "Procesar matriz"}
          </button>
        </form>

        {error && <p className="error">{error}</p>}
      </section>

      {result && (
        <section className="results">
          <h2>Resultados</h2>

          <div className="results-grid">
            <MatrixDisplay
              title="Matriz original"
              matrix={result.originalMatrix}
            />

            <MatrixDisplay
              title="Matriz rotada"
              matrix={result.rotatedMatrix}
            />

            <MatrixDisplay title="Matriz Q" matrix={result.qMatrix} />

            <MatrixDisplay title="Matriz R" matrix={result.rMatrix} />
          </div>

          <div className="result-card statistics">
            <StatisticsDashboard
              qStatistics={result.statistics.q_statistics}
              rStatistics={result.statistics.r_statistics}
            />
          </div>
        </section>
      )}
    </main>
  );
}

export default App;
