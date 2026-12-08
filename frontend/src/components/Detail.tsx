import { useEffect, useState } from "react";
import { type Component, KINDS, LANGS, QUADRANTS, dsLabel } from "../types";

function Links({ title, items, onSelect, data }: { title: string; items: string[]; onSelect: (n: string) => void; data?: boolean }) {
  if (!items.length) return null;
  return (
    <div className="links">
      <div className="k">{title}</div>
      <div className="chips">
        {items.map((n) =>
          data ? (
            <span key={n} className="chip mono" title={n}>{dsLabel(n)}</span>
          ) : (
            <button key={n} className="chip link mono" onClick={() => onSelect(n)}>{n}</button>
          ),
        )}
      </div>
    </div>
  );
}

function Meter({ label, value }: { label: string; value: number }) {
  return (
    <div className="meter-row">
      <span>{label}</span>
      <div className="meter" role="meter" aria-valuenow={value} aria-valuemin={0} aria-valuemax={100} aria-label={label}>
        <i style={{ width: `${value}%` }} />
        <b style={{ left: "50%" }} />
      </div>
      <b className="num">{value}</b>
    </div>
  );
}

export function Detail({ c, source, onSelect, onClose }: { c: Component; source?: string; onSelect: (n: string) => void; onClose: () => void }) {
  const [showSrc, setShowSrc] = useState(false);
  useEffect(() => setShowSrc(false), [c.name]);
  useEffect(() => {
    const k = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  const metrics: [string, number][] = [
    ["Líneas", c.loc],
    ["Ciclomática", c.cyclomatic],
    ["Lo invocan", c.callers.length],
    ["Datos compartidos", c.shared_data],
    ["GO TO", c.goto],
    ["ALTER", c.alter],
    ["REDEFINES", c.redefines],
    ["Llamadas dinámicas", c.dynamic_calls],
  ];
  return (
    <aside className="drawer" aria-label={`Detalle de ${c.name}`}>
      <div className="spread">
        <div>
          <h2 className="mono">{c.name}</h2>
          <div className="muted small">
            {LANGS[c.lang]} · {KINDS[c.kind]}
            {c.online ? " · online" : ""} · <span className="mono">{c.file}</span>
          </div>
        </div>
        <button className="ghost" onClick={onClose} aria-label="Cerrar">✕</button>
      </div>
      <div className={"reco q-" + c.quadrant}>
        <div className="reco-head">
          <b>{QUADRANTS[c.quadrant].label}</b>
          {c.wave > 0 && <span>Ola {c.wave}</span>}
          {c.effort && <span title="Esfuerzo relativo según líneas y complejidad">Esfuerzo {c.effort}</span>}
        </div>
        <p>{c.recommendation}</p>
      </div>
      {c.kind !== "job" && c.kind !== "copy" && c.kind !== "area-datos" && (
        <>
          <Meter label="Complejidad" value={c.complexity} />
          <Meter label="Acoplamiento" value={c.coupling} />
        </>
      )}
      <h3>Por qué</h3>
      <ul className="reasons">
        {c.reasons.map((r, i) => <li key={i}>{r}</li>)}
      </ul>
      <div className="metrics">
        {metrics.filter(([k, v]) => v > 0 || k === "Líneas").map(([k, v]) => (
          <div key={k}><span>{k}</span><b>{v}</b></div>
        ))}
      </div>
      <Links title="Invoca" items={c.calls} onSelect={onSelect} />
      <Links title="Lo invocan" items={c.callers} onSelect={onSelect} />
      <Links title="Ejecuta" items={c.runs} onSelect={onSelect} />
      <Links title="Usa" items={c.uses} onSelect={onSelect} />
      <Links title="Lo usan" items={c.used_by} onSelect={onSelect} />
      <Links title="Lee" items={c.reads} onSelect={onSelect} data />
      <Links title="Escribe" items={c.writes} onSelect={onSelect} data />
      <Links title="Fuera del análisis" items={c.external} onSelect={onSelect} data />
      {source !== undefined && (
        <div>
          <button onClick={() => setShowSrc(!showSrc)}>{showSrc ? "Ocultar fuente" : "Ver fuente"}</button>
          {showSrc && (
            <pre className="source">
              {source.replace(/\r/g, "").split("\n").map((l, i) => (
                <div key={i}><span className="ln">{i + 1}</span>{l || " "}</div>
              ))}
            </pre>
          )}
        </div>
      )}
    </aside>
  );
}
