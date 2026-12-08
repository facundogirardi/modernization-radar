import { useMemo, useState } from "react";
import { type Component, isCode } from "../types";

const COL_W = 190;
const NODE_W = 130;
const NODE_H = 28;
const ROW_H = 42;
const TOP = 34;

interface Node {
  c: Component;
  col: number;
  row: number;
  x: number;
  y: number;
}

// Grafo en capas: una columna por ola (y una última para los jobs). Las aristas sólidas son
// llamadas entre programas; las punteadas, jobs que ejecutan programas.
export function Graph({ components, onSelect }: { components: Component[]; onSelect: (n: string) => void }) {
  const [hover, setHover] = useState<string | null>(null);

  const { nodes, edges, cols, width, height } = useMemo(() => {
    const live = components.filter((c) => !c.dead && (isCode(c) || c.kind === "job"));
    const maxWave = Math.max(1, ...live.filter(isCode).map((c) => c.wave));
    const colOf = (c: Component) => (c.kind === "job" ? maxWave : c.wave - 1);
    const byCol: Component[][] = Array.from({ length: maxWave + 1 }, () => []);
    live.forEach((c) => byCol[colOf(c)].push(c));
    // Ordenar cada columna por el baricentro de sus vecinos en columnas anteriores (menos cruces).
    const pos = new Map<string, number>();
    byCol.forEach((col, i) => {
      if (i === 0) col.sort((a, b) => b.callers.length - a.callers.length || a.name.localeCompare(b.name));
      else {
        const bary = (c: Component) => {
          const ns = [...c.calls, ...c.runs].map((n) => pos.get(n)).filter((v): v is number => v !== undefined);
          return ns.length ? ns.reduce((a, b) => a + b, 0) / ns.length : 999;
        };
        col.sort((a, b) => bary(a) - bary(b) || a.name.localeCompare(b.name));
      }
      col.forEach((c, r) => pos.set(c.name, r));
    });
    const nodes = new Map<string, Node>();
    byCol.forEach((col, i) => col.forEach((c, r) => nodes.set(c.name, { c, col: i, row: r, x: 16 + i * COL_W, y: TOP + r * ROW_H })));
    const edges: { from: Node; to: Node; run: boolean }[] = [];
    nodes.forEach((n) => {
      n.c.calls.forEach((t) => nodes.has(t) && edges.push({ from: n, to: nodes.get(t)!, run: false }));
      n.c.runs.forEach((t) => nodes.has(t) && edges.push({ from: n, to: nodes.get(t)!, run: true }));
    });
    const rows = Math.max(...byCol.map((c) => c.length), 1);
    return { nodes, edges, cols: byCol.length, width: 16 + byCol.length * COL_W, height: TOP + rows * ROW_H + 8 };
  }, [components]);

  const near = useMemo(() => {
    if (!hover) return null;
    const s = new Set([hover]);
    edges.forEach((e) => {
      if (e.from.c.name === hover) s.add(e.to.c.name);
      if (e.to.c.name === hover) s.add(e.from.c.name);
    });
    return s;
  }, [hover, edges]);

  return (
    <div className="graph-wrap">
      <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} role="img" aria-label="Grafo de dependencias por ola de migración">
        {Array.from({ length: cols }, (_, i) => (
          <text key={i} x={16 + i * COL_W} y={18} className="col-title">
            {i === cols - 1 ? "Jobs (corte final)" : `Ola ${i + 1}`}
          </text>
        ))}
        {edges.map((e, i) => {
          // Las llamadas van del que llama (derecha) al llamado (izquierda o misma columna).
          const x1 = e.from.x;
          const y1 = e.from.y + NODE_H / 2;
          const x2 = e.to.x + NODE_W;
          const y2 = e.to.y + NODE_H / 2;
          const same = e.from.col === e.to.col;
          const d = same
            ? `M${e.from.x + NODE_W} ${y1} C${e.from.x + NODE_W + 30} ${y1} ${x2 + 30} ${y2} ${x2} ${y2}`
            : `M${x1} ${y1} C${x1 - 40} ${y1} ${x2 + 40} ${y2} ${x2} ${y2}`;
          const on = !near || (near.has(e.from.c.name) && near.has(e.to.c.name) && (e.from.c.name === hover || e.to.c.name === hover));
          return <path key={i} d={d} className={"edge" + (e.run ? " run" : "") + (on ? "" : " faded")} />;
        })}
        {[...nodes.values()].map((n) => {
          const on = !near || near.has(n.c.name);
          return (
            <g
              key={n.c.name}
              transform={`translate(${n.x} ${n.y})`}
              className={"node q-" + n.c.quadrant + (on ? "" : " faded")}
              onMouseEnter={() => setHover(n.c.name)}
              onMouseLeave={() => setHover(null)}
              onClick={() => onSelect(n.c.name)}
              tabIndex={0}
              role="button"
              aria-label={n.c.name}
              onKeyDown={(e) => e.key === "Enter" && onSelect(n.c.name)}
            >
              <rect width={NODE_W} height={NODE_H} rx={6} />
              <rect width={4} height={NODE_H} rx={2} className="lang" style={{ fill: n.c.kind === "job" ? "var(--text-secondary)" : n.c.lang === "cobol" ? "var(--series-2)" : "var(--series-1)" }} />
              <text x={12} y={18}>{n.c.name}</text>
              <text x={NODE_W - 8} y={18} textAnchor="end" className="node-q">{n.c.kind === "job" ? "job" : n.c.effort}</text>
            </g>
          );
        })}
      </svg>
    </div>
  );
}
