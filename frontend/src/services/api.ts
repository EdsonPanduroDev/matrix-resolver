const API_URL = import.meta.env.DEV ? "http://localhost:3000" : "/api";

if (!API_URL) {
  throw new Error("VITE_API_URL no está configurada. Revisa el archivo .env");
}

export type Matrix = number[][];

export interface MatrixStatistics {
  average: number;
  isDiagonal: boolean;
  maximum: number;
  minimum: number;
  sum: number;
}

export interface ProcessResponse {
  originalMatrix: Matrix;
  rotatedMatrix: Matrix;
  qMatrix: Matrix;
  rMatrix: Matrix;
  statistics: {
    q_statistics: MatrixStatistics;
    r_statistics: MatrixStatistics;
  };
}

interface LoginResponse {
  access_token: string;
  refresh_token: string;
}

async function request<T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> {
  const response = await fetch(`${API_URL}${endpoint}`, options);

  const data = await response.json().catch(() => ({}));

  if (!response.ok) {
    throw new Error(data.error || `Error HTTP ${response.status}`);
  }

  return data as T;
}

export async function login(
  email: string,
  password: string,
): Promise<LoginResponse> {
  return request<LoginResponse>("/auth/login", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ email, password }),
  });
}

export async function logout(refreshToken: string): Promise<void> {
  await request("/auth/logout", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      refresh_token: refreshToken,
    }),
  });
}

export async function processMatrix(
  matrix: Matrix,
  token: string,
): Promise<ProcessResponse> {
  return request<ProcessResponse>("/process-matrix", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ matrix }),
  });
}
