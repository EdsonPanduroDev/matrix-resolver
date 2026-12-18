import type { Matrix } from "../services/api";

interface Props {
  title: string;
  matrix: Matrix;
}

function MatrixDisplay({ title, matrix }: Props) {
  return (
    <div className="result-card">
      <h3>{title}</h3>

      <pre>{matrix.map((row) => `[ ${row.join(", ")} ]`).join("\n")}</pre>
    </div>
  );
}

export default MatrixDisplay;
