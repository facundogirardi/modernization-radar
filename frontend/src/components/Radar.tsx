import { useMemo, useState } from "react";
import { type Component, KINDS, LANGS, QUADRANTS, isCode } from "../types";

const W = 640;
const H = 470;
const M = { top: 16, right: 18, bottom: 44, left: 52 };
const PW = W - M.left - M.right;
const PH = H - M.top - M.bottom;
const x = (v: number) => M.left + (v / 100) * PW;
const y = (v: number) => M.top + PH - (v / 100) * PH;

// Pequeño desplazamiento determinístico para que puntos idénticos no se tapen.
function jitter(name: string): [number, number] {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.charCodeAt(0)) | 0;
  return [((h & 0xff) / 255 - 0.5) * 8, (((h >> 8) & 0xff) / 255 - 0.5) * 8];
}

interface Placed {
  c: Component;
  cx: number;
  cy: number;
}

export function Radar({ components, selected, onSelect }: { components: Component[]; selected?: string; onSelect: (n: string) => void }) {
  const [hover, setHover] = useState<Placed | null>(null);
  const pts = useMemo<Placed[]>(
    () =>
      components.filter(isCode).map((c) => {
        const [jx, jy] = jitter(c.name);
        return { c, cx: x(c.coupling) + jx, cy: y(c.complexity) + jy };
      }),
    [components],
  );

  // Etiquetas directas: a la derecha, si choca a la izquierda, si no hay lugar se omite (queda el tooltip).
  const labels = useMemo(() => {
    const boxes: { x1: number; y1: number; x2: number; y2: number }[] = pts.map((p) => ({ x1: p.cx - 6, y1: p.cy - 6, x2: p.cx + 6, y2: p.cy + 6 }));
    // Los nombres de los cuadrantes también ocupan lugar.
    const cw = (q: keyof typeof QUADRANTS) => QUADRANTS[q].label.length * 8.2;
    boxes.push(
      { x1: M.left, y1: M.top + PH - 22, x2: M.left + 12 + cw("migrar"), y2: M.top + PH },
      { x1: M.left + PW - 12 - cw("envolver"), y1: M.top + PH - 22, x2: M.left + PW, y2: M.top + PH },
      { x1: M.left, y1: M.top, x2: M.left + 12 + cw("redisenar"), y2: M.top + 22 },
      { x1: M.left + PW - 12 - cw("nucleo"), y1: M.top, x2: M.left + PW, y2: M.top + 22 },
    );
    const out: { p: Placed; tx: number; anchor: "start" | "end" }[] = [];
    const ordered = [...pts].sort((a, b) => Number(a.c.dead) - Number(b.c.dead) || b.c.risk - a.c.risk);
    for (const p of ordered) {
      const w = p.c.name.length * 6.6 + 4;
      for (const side of ["start", "end"] as const) {
        const x1 = side === "start" ? p.cx + 9 : p.cx - 9 - w;
        const box = { x1, y1: p.cy - 7, x2: x1 + w, y2: p.cy + 7 };
        const inside = box.x1 > M.left && box.x2 < W - M.right && box.y1 > M.top;
        const hit = boxes.some((b) => box.x1 < b.x2 && box.x2 > b.x1 && box.y1 < b.y2 && box.y2 > b.y1);
        if (inside && !hit) {
          boxes.push(box);
          out.push({ p, tx: side === "start" ? p.cx + 9 : p.cx - 9, anchor: side });
          break;
        }
      }
    }
    return out;
  }, [pts]);

  const corner = (q: keyof typeof QUADRANTS, cx: number, cy: number, anchor: "start" | "end") => (
    <text x={cx} y={cy} textAnchor={anchor} className="quad-label">
      {QUADRANTS[q].label}
    </text>
  );

  return (
    <div className="radar">
      <div className="legend" aria-hidden>
        <span><i className="dot" style={{ background: "var(--series-1)" }} />Natural</span>
        <span><i className="dot" style={{ background: "var(--series-2)" }} />COBOL</span>
        <span><i className="dot hollow" />Sin uso (retirar)</span>
      </div>
      <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label="Radar: complejidad versus acoplamiento de cada programa" onMouseLeave={() => setHover(null)}>
        {[25, 75].map((v) => (
          <g key={v} className="grid">
            <line x1={x(v)} x2={x(v)} y1={M.top} y2={M.top + PH} />
            <line x1={M.left} x2={M.left + PW} y1={y(v)} y2={y(v)} />
          </g>
        ))}
        <rect x={M.left} y={M.top} width={PW} height={PH} className="frame" />
        <line x1={x(50)} x2={x(50)} y1={M.top} y2={M.top + PH} className="divider" />
        <line x1={M.left} x2={M.left + PW} y1={y(50)} y2={y(50)} className="divider" />
        {corner("migrar", M.left + 8, M.top + PH - 8, "start")}
        {corner("envolver", M.left + PW - 8, M.top + PH - 8, "end")}
        {corner("redisenar", M.left + 8, M.top + 16, "start")}
        {corner("nucleo", M.left + PW - 8, M.top + 16, "end")}
        {[0, 50, 100].map((v) => (
          <g key={v} className="axis">
            <text x={x(v)} y={M.top + PH + 16} textAnchor="middle">{v}</text>
            <text x={M.left - 8} y={y(v) + 4} textAnchor="end">{v}</text>
          </g>
        ))}
        <text x={M.left + PW / 2} y={H - 6} textAnchor="middle" className="axis-title">Acoplamiento → (cuánto depende el resto de él)</text>
        <text transform={`translate(14 ${M.top + PH / 2}) rotate(-90)`} textAnchor="middle" className="axis-title">Complejidad →</text>

        {pts.map((p) => (
          <circle
            key={p.c.name}
            cx={p.cx}
            cy={p.cy}
            r={p.c.name === selected ? 7.5 : 5.5}
            className={"pt" + (p.c.dead ? " dead" : "") + (p.c.name === selected ? " sel" : "")}
            style={p.c.dead ? undefined : { fill: p.c.lang === "cobol" ? "var(--series-2)" : "var(--series-1)" }}
          />
        ))}
        {labels.map(({ p, tx, anchor }) => (
          <text key={p.c.name} x={tx} y={p.cy + 4} textAnchor={anchor} className={"pt-label" + (p.c.dead ? " muted" : "")}>
            {p.c.name}
          </text>
        ))}
        {/* Zonas de hover más grandes que la marca. */}
        {pts.map((p) => (
          <circle
            key={"h" + p.c.name}
            cx={p.cx}
            cy={p.cy}
            r={13}
            className="hit"
            tabIndex={0}
            role="button"
            aria-label={`${p.c.name}: complejidad ${p.c.complexity}, acoplamiento ${p.c.coupling}, ${QUADRANTS[p.c.quadrant].label}`}
            onMouseEnter={() => setHover(p)}
            onFocus={() => setHover(p)}
            onBlur={() => setHover(null)}
            onClick={() => onSelect(p.c.name)}
            onKeyDown={(e) => (e.key === "Enter" || e.key === " ") && onSelect(p.c.name)}
          />
        ))}
      </svg>
      {hover && (
        <div className="tooltip" style={{ left: `${(hover.cx / W) * 100}%`, top: `${(hover.cy / H) * 100}%` }}>
          <b>{hover.c.name}</b> <span className="muted">{LANGS[hover.c.lang]} · {KINDS[hover.c.kind]}{hover.c.online ? " online" : ""}</span>
          <div className="tt-grid">
            <span>Complejidad</span><b>{hover.c.complexity}</b>
            <span>Acoplamiento</span><b>{hover.c.coupling}</b>
            <span>Líneas</span><b>{hover.c.loc}</b>
          </div>
          <div>{QUADRANTS[hover.c.quadrant].label}{hover.c.wave ? ` · ola ${hover.c.wave}` : ""}</div>
        </div>
      )}
    </div>
  );
}
