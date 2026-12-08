import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Datasets } from "./components/Datasets";
import { Detail } from "./components/Detail";
import { Graph } from "./components/Graph";
import { Inventory } from "./components/Inventory";
import { Radar } from "./components/Radar";
import { Waves } from "./components/Waves";
import { exportCSV, exportJSON, exportMarkdown } from "./export";
import { type Report, QUADRANTS, type Quadrant } from "./types";

const TABS = [
  ["resumen", "Radar"],
  ["plan", "Plan por olas"],
  ["dependencias", "Dependencias"],
  ["inventario", "Inventario"],
  ["datos", "Linaje de datos"],
] as const;
type Tab = (typeof TABS)[number][0];

const SAMPLE_TITLE = "Banco de ejemplo (ficticio): préstamos y cuentas";

function readHash(): { sample: boolean; tab: Tab } {
  const [a, b] = location.hash.replace(/^#\/?/, "").split("/");
  const tab = (TABS.find(([k]) => k === b)?.[0] ?? "resumen") as Tab;
  return { sample: a === "ejemplo", tab };
}

export function App() {
  const [report, setReport] = useState<Report | null>(null);
  const [title, setTitle] = useState("");
  const [isSample, setIsSample] = useState(false);
  const [tab, setTab] = useState<Tab>(readHash().tab);
  const [sel, setSel] = useState<string | null>(null);
  const [quadFilter, setQuadFilter] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [drag, setDrag] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const dirRef = useRef<HTMLInputElement>(null);

  const loadSample = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      const r = await fetch("/api/sample");
      if (!r.ok) throw new Error("No se pudo cargar el ejemplo");
      setReport(await r.json());
      setTitle(SAMPLE_TITLE);
      setIsSample(true);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    if (readHash().sample) loadSample();
    const onHash = () => setTab(readHash().tab);
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, [loadSample]);

  useEffect(() => {
    if (report && isSample) history.replaceState(null, "", `#ejemplo/${tab}`);
    else if (report) history.replaceState(null, "", `#${tab}`);
  }, [tab, report, isSample]);

  const analyze = async (files: File[]) => {
    if (!files.length) return;
    setBusy(true);
    setError("");
    const fd = new FormData();
    for (const f of files) fd.append("files", f, (f as File & { webkitRelativePath?: string }).webkitRelativePath || f.name);
    try {
      const r = await fetch("/api/analyze", { method: "POST", body: fd });
      const body = await r.json().catch(() => ({}));
      if (!r.ok) throw new Error(body.error ?? `Error ${r.status}`);
      setReport(body);
      setTitle(files.length === 1 ? files[0].name : `${files.length} archivos`);
      setIsSample(false);
      setTab("resumen");
      setSel(null);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const byName = useMemo(() => new Map((report?.components ?? []).map((c) => [c.name, c])), [report]);
  const selected = sel ? byName.get(sel) : undefined;
  const reset = () => {
    setReport(null);
    setSel(null);
    history.replaceState(null, "", location.pathname);
  };
  const goQuadrant = (q: string) => {
    setQuadFilter(q);
    setTab("inventario");
  };

  return (
    <div className="app">
      <header className="top">
        <button className="brand" onClick={reset} aria-label="Inicio">
          <img src="/favicon.svg" alt="" width={26} height={26} />
          <span>modernization-radar</span>
        </button>
        {report && (
          <nav className="tabs" aria-label="Secciones">
            {TABS.map(([k, label]) => (
              <button key={k} className={tab === k ? "active" : ""} aria-current={tab === k ? "page" : undefined} onClick={() => { setQuadFilter(""); setTab(k); }}>
                {label}
              </button>
            ))}
          </nav>
        )}
        {report && (
          <div className="row">
            <details className="menu">
              <summary>Exportar</summary>
              <div>
                <button onClick={() => exportMarkdown(report, title)}>Plan (Markdown)</button>
                <button onClick={() => exportCSV(report)}>Inventario (CSV)</button>
                <button onClick={() => exportJSON(report)}>Análisis completo (JSON)</button>
              </div>
            </details>
            <button className="primary" onClick={reset}>Analizar otro</button>
          </div>
        )}
      </header>

      {!report && (
        <main className="landing">
          <section className="hero">
            <h1>¿Por dónde empiezo a migrar el mainframe?</h1>
            <p>
              Subí los fuentes <b>Natural</b>, <b>COBOL</b> y <b>JCL</b> de un sistema y el radar arma el inventario, el grafo de
              llamadas, el linaje de datos entre jobs y programas, un puntaje de complejidad y acoplamiento por componente, y un{" "}
              <b>plan de migración en olas</b>: qué migrar ya, qué envolver con una API, qué rediseñar y qué código muerto retirar.
            </p>
            <div className="row">
              <button className="primary big" onClick={loadSample} disabled={busy}>Ver el ejemplo</button>
              <span className="muted small">Un sistema ficticio de préstamos y cuentas: 28 fuentes, 3 jobs.</span>
            </div>
          </section>
          <section
            className={"drop" + (drag ? " over" : "")}
            onDragOver={(e) => { e.preventDefault(); setDrag(true); }}
            onDragLeave={() => setDrag(false)}
            onDrop={(e) => { e.preventDefault(); setDrag(false); analyze([...e.dataTransfer.files]); }}
          >
            <h2>Analizar tus fuentes</h2>
            <p className="muted">Arrastrá archivos o un ZIP. Extensiones reconocidas: .NSP .NSN .NSS .NSL .NSA .NSC, .cbl .cob .cpy, .jcl — o sin extensión: el radar detecta el lenguaje por el contenido.</p>
            <div className="row">
              <button onClick={() => fileRef.current?.click()} disabled={busy}>Elegir archivos o ZIP</button>
              <button onClick={() => dirRef.current?.click()} disabled={busy}>Elegir carpeta</button>
            </div>
            <input ref={fileRef} type="file" multiple hidden onChange={(e) => analyze([...(e.target.files ?? [])])} />
            <input ref={dirRef} type="file" hidden {...({ webkitdirectory: "" } as object)} onChange={(e) => analyze([...(e.target.files ?? [])])} />
            <p className="small muted">🔒 El análisis se hace en memoria y no se guarda nada. Igual, no subas código de tu empresa a un servicio público sin autorización: podés correr el radar en tu máquina (ver README).</p>
          </section>
          {busy && <div className="center"><div className="spinner" aria-label="Analizando" /></div>}
          {error && <div className="error" role="alert">{error}</div>}
          <section className="how">
            <div><b>1. Inventario y dependencias</b><p>CALLNAT, FETCH, PERFORM de subrutinas externas, CALL, LINK/XCTL de CICS, COPY, USING de áreas de datos y los programas que corre cada paso de JCL (incluido Natural batch y DB2 por IKJEFT01).</p></div>
            <div><b>2. Linaje de datos</b><p>Archivos ADABAS por vista, tablas DB2, VSAM de CICS y datasets del JCL, cruzando DD con SELECT/ASSIGN de COBOL y work files de Natural.</p></div>
            <div><b>3. Riesgo y estrategia</b><p>Complejidad (ciclomática, GO TO, ALTER, REDEFINES, llamadas dinámicas) contra acoplamiento (quién depende, datos compartidos, pantallas) → migrar, envolver, rediseñar o retirar.</p></div>
            <div><b>4. Olas</b><p>Orden topológico del grafo: primero los servicios compartidos, lo complejo después, los jobs cuando migró su último programa.</p></div>
          </section>
        </main>
      )}

      {report && (
        <main className="content">
          <div className="spread title-row">
            <div>
              <h1>{title}</h1>
              <div className="muted small">{report.summary.files} archivos · {report.summary.loc.toLocaleString("es-AR")} líneas</div>
            </div>
          </div>
          {tab === "resumen" && <Summary report={report} onSelect={setSel} selected={sel ?? undefined} onQuadrant={goQuadrant} />}
          {tab === "plan" && <Waves report={report} byName={byName} onSelect={setSel} />}
          {tab === "dependencias" && (
            <div className="stack">
              <p className="muted small">Cada columna es una ola. Línea continua: llamada entre programas (va del que llama al llamado). Línea punteada: el job ejecuta el programa. Pasá el mouse por un componente para resaltar sus vecinos.</p>
              <div className="card"><Graph components={report.components} onSelect={setSel} /></div>
            </div>
          )}
          {tab === "inventario" && <Inventory key={quadFilter} components={report.components} onSelect={setSel} initialQuadrant={quadFilter} />}
          {tab === "datos" && <Datasets datasets={report.datasets} onSelect={setSel} />}
        </main>
      )}

      {selected && (
        <>
          <div className="scrim" onClick={() => setSel(null)} />
          <Detail c={selected} source={report?.sources?.[selected.file]} onSelect={(n) => byName.has(n) && setSel(n)} onClose={() => setSel(null)} />
        </>
      )}
      <footer className="foot muted small">
        Hecho en Go + TypeScript por <a href="https://github.com/facundogirardi">Facundo Girardi</a> · <a href="https://github.com/facundogirardi/modernization-radar">código fuente</a>
      </footer>
    </div>
  );
}

function Summary({ report, onSelect, selected, onQuadrant }: { report: Report; onSelect: (n: string) => void; selected?: string; onQuadrant: (q: string) => void }) {
  const s = report.summary;
  const quads: Quadrant[] = ["migrar", "envolver", "redisenar", "nucleo", "retirar"];
  const inQ = (q: Quadrant) => report.components.filter((c) => c.quadrant === q);
  const locOf = (q: Quadrant) => inQ(q).reduce((a, c) => a + c.loc, 0);
  const first = report.waves[0]?.components.slice(0, 3) ?? [];
  return (
    <div className="stack">
      <div className="tiles">
        <div className="tile"><div className="k">Programas</div><div className="v">{s.programs}</div><div className="d">{s.jobs} jobs · {s.datasets} datos</div></div>
        <div className="tile"><div className="k">Listo para migrar</div><div className="v">{s.ready_pct}%</div><div className="d">del código, con bajo riesgo</div></div>
        <div className="tile"><div className="k">Para retirar</div><div className="v">{s.by_quadrant["retirar"] ?? 0}</div><div className="d">{s.dead_loc} líneas que no hace falta migrar</div></div>
        <div className="tile"><div className="k">Olas</div><div className="v">{s.waves}</div><div className="d">orden según dependencias</div></div>
      </div>
      <div className="grid-radar">
        <div className="card">
          <h2>Radar de modernización</h2>
          <p className="muted small">Cada punto es un programa. Arriba: más complejo. A la derecha: más componentes dependen de él. Tocá un punto para ver el detalle.</p>
          <Radar components={report.components} selected={selected} onSelect={onSelect} />
        </div>
        <div className="stack">
          {quads.map((q) => {
            const n = inQ(q).length;
            return (
              <button key={q} className={"quad-card q-" + q} onClick={() => onQuadrant(q)} disabled={!n}>
                <span className="spread"><b>{QUADRANTS[q].label}</b><span className="num">{n} · {locOf(q)} líneas</span></span>
                <span className="small muted">{QUADRANTS[q].hint}</span>
              </button>
            );
          })}
          {first.length > 0 && (
            <div className="card">
              <h3>Por dónde empezar</h3>
              <p className="small muted">Los de menor riesgo de la ola 1:</p>
              <div className="chips">{first.map((n) => <button key={n} className="chip link mono" onClick={() => onSelect(n)}>{n}</button>)}</div>
            </div>
          )}
        </div>
      </div>
      {s.external.length > 0 && (
        <div className="card small"><b>Referencias a componentes que no están en el análisis:</b> <span className="mono">{s.external.join(", ")}</span></div>
      )}
      {report.warnings.length > 0 && (
        <details className="card small"><summary>{report.warnings.length} avisos</summary><ul>{report.warnings.map((w, i) => <li key={i}>{w}</li>)}</ul></details>
      )}
    </div>
  );
}
