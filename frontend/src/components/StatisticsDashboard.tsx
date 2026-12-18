import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import type { MatrixStatistics } from "../services/api";

interface Props {
  qStatistics: MatrixStatistics;
  rStatistics: MatrixStatistics;
}

function StatisticsCards({
  title,
  statistics,
}: {
  title: string;
  statistics: MatrixStatistics;
}) {
  const values = [
    { label: "Promedio", value: statistics.average },
    { label: "Máximo", value: statistics.maximum },
    { label: "Mínimo", value: statistics.minimum },
    { label: "Suma", value: statistics.sum },
  ];

  return (
    <div className="statistics-section">
      <h3>{title}</h3>

      <div className="statistics-grid">
        {values.map((item) => (
          <div className="stat-card" key={item.label}>
            <span>{item.label}</span>
            <strong>{item.value.toFixed(4)}</strong>
          </div>
        ))}
      </div>

      <p className="diagonal-status">
        Matriz diagonal: <strong>{statistics.isDiagonal ? "Sí" : "No"}</strong>
      </p>
    </div>
  );
}

function StatisticsChart({
  title,
  statistics,
}: {
  title: string;
  statistics: MatrixStatistics;
}) {
  const data = [
    { name: "Promedio", value: statistics.average },
    { name: "Máximo", value: statistics.maximum },
    { name: "Mínimo", value: statistics.minimum },
  ];

  return (
    <div className="chart-card">
      <h3>{title}</h3>

      <ResponsiveContainer width="100%" height={280}>
        <BarChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" />
          <YAxis />
          <Tooltip formatter={(value) => Number(value).toFixed(4)} />
          <Bar dataKey="value" fill="#2563eb" />
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
}

function StatisticsDashboard({ qStatistics, rStatistics }: Props) {
  return (
    <section className="statistics-dashboard">
      <h2>Estadísticas</h2>

      <StatisticsCards title="Estadísticas de Q" statistics={qStatistics} />

      <StatisticsCards title="Estadísticas de R" statistics={rStatistics} />

      <h2>Comparación gráfica</h2>

      <div className="charts-grid">
        <StatisticsChart title="Matriz Q" statistics={qStatistics} />

        <StatisticsChart title="Matriz R" statistics={rStatistics} />
      </div>
    </section>
  );
}

export default StatisticsDashboard;
