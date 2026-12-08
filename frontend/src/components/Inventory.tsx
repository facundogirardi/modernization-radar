import { useMemo, useState } from "react";
import { type Component, KINDS, LANGS, QUADRANTS, type Quadrant } from "../types";

type Key = "name" | "lang" | "kind" | "loc" | "complexity" | "coupling" | "quadrant" | "wave" | "effort";
const COLS: [Key, string, boolean][] = [
  ["name", "Nombre", false],
  ["lang", "Lenguaje", false],
  ["kind", "Tipo", false],
  ["loc", "Líneas", true],
  ["complexity", "Complejidad", true],
  ["coupling", "Acoplamiento", true],
  ["quadrant", "Recomendación", false],
  ["wave", "Ola", true],
  ["effort", "Esfuerzo", false],
];
const EFFORT: Record<string, number> = { S: 1, M: 2, L: 3, XL: 4 };

export function Inventory({ components, onSelect, initialQuadrant = "" }: { components: Component[]; onSelect: (n: string) => void; initialQuadrant?: string }) {
  const [q, setQ] = useState("");
  const [lang, setLang] = useState("");
  const [quad, setQuad] = useState(initialQuadrant);
  const [sort, setSort] = useState<{ k: Key; desc: boolean }>({ k: "wave", desc: false });

  const rows = useMemo(() => {
    const t = q.trim().toUpperCase();
    const r = components.filter((c) => (!t || c.name.includes(t) || c.file.toUpperCase().includes(t)) && (!lang || c.lang === lang) && (!quad || c.quadrant === quad));
    const val = (c: Component): string | number => (sort.k === "effort" ? EFFORT[c.effort] ?? 0 : sort.k === "wave" ? c.wave || 99 : c[sort.k]);
    return r.sort((a, b) => {
      const va = val(a), vb = val(b);
      const d = typeof va === "number" && typeof vb === "number" ? va - vb : String(va).localeCompare(String(vb));
      return (sort.desc ? -d : d) || a.name.localeCompare(b.name);
    });
  }, [components, q, lang, quad, sort]);

  return (
    <div className="stack">
      <div className="row filters">
        <input type="search" placeholder="Buscar programa o archivo" value={q} onChange={(e) => setQ(e.target.value)} aria-label="Buscar" />
        <select value={lang} onChange={(e) => setLang(e.target.value)} aria-label="Lenguaje">
          <option value="">Todos los lenguajes</option>
          {Object.entries(LANGS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
        </select>
        <select value={quad} onChange={(e) => setQuad(e.target.value)} aria-label="Recomendación">
          <option value="">Todas las recomendaciones</option>
          {Object.entries(QUADRANTS).map(([k, v]) => <option key={k} value={k}>{v.label}</option>)}
        </select>
        <span className="muted small">{rows.length} de {components.length}</span>
      </div>
      <div className="card table-wrap">
        <table>
          <thead>
            <tr>
              {COLS.map(([k, label, num]) => (
                <th key={k} className={num ? "num" : ""} aria-sort={sort.k === k ? (sort.desc ? "descending" : "ascending") : "none"}>
                  <button className="th" onClick={() => setSort({ k, desc: sort.k === k ? !sort.desc : num })}>
                    {label}{sort.k === k ? (sort.desc ? " ↓" : " ↑") : ""}
                  </button>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((c) => (
              <tr key={c.name} className="clickable" onClick={() => onSelect(c.name)}>
                <td className="mono"><b>{c.name}</b>{c.online && <span className="tag">online</span>}</td>
                <td>{LANGS[c.lang]}</td>
                <td>{KINDS[c.kind]}</td>
                <td className="num">{c.loc}</td>
                <td className="num">{c.kind === "job" || c.kind === "copy" || c.kind === "area-datos" ? "—" : c.complexity}</td>
                <td className="num">{c.kind === "copy" || c.kind === "area-datos" ? "—" : c.coupling}</td>
                <td><span className={"chip q-" + c.quadrant}>{QUADRANTS[c.quadrant as Quadrant].label}</span></td>
                <td className="num">{c.wave || "—"}</td>
                <td>{c.effort || "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
