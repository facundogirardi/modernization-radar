import { type Dataset, dsLabel } from "../types";

const KIND: Record<string, string> = { adabas: "ADABAS", db2: "DB2", vsam: "VSAM", archivo: "Archivo" };

export function Datasets({ datasets, onSelect }: { datasets: Dataset[]; onSelect: (n: string) => void }) {
  const names = (l: string[]) =>
    l.length ? l.map((n) => <button key={n} className="chip link mono" onClick={() => onSelect(n)}>{n}</button>) : <span className="muted">—</span>;
  return (
    <div className="stack">
      <p className="muted small">
        Linaje de datos: quién escribe y quién lee cada archivo, tabla o archivo ADABAS. Se cruzan los DD del JCL con los
        <span className="mono"> SELECT … ASSIGN</span> de COBOL y los <span className="mono">CMWKFnn</span> de Natural. Un dato con
        varios escritores o que pasa de un lenguaje a otro marca componentes que conviene migrar juntos.
      </p>
      <div className="card table-wrap">
        <table>
          <thead>
            <tr><th>Dato</th><th>Tipo</th><th>Lo escriben</th><th>Lo leen</th></tr>
          </thead>
          <tbody>
            {datasets.map((d) => (
              <tr key={d.name}>
                <td className="mono"><b>{dsLabel(d.name)}</b></td>
                <td>{KIND[d.kind] ?? d.kind}</td>
                <td><div className="chips">{names(d.writers)}</div></td>
                <td><div className="chips">{names(d.readers)}</div></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
