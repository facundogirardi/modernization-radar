import { type Component, type Report, LANGS, QUADRANTS } from "../types";

export function Waves({ report, byName, onSelect }: { report: Report; byName: Map<string, Component>; onSelect: (n: string) => void }) {
  const dead = report.components.filter((c) => c.dead);
  const card = (n: string) => {
    const c = byName.get(n)!;
    return (
      <button key={n} className="wcard" onClick={() => onSelect(n)}>
        <span className="spread">
          <b className="mono">{c.name}</b>
          <span className="muted small">{c.effort}</span>
        </span>
        <span className="small muted">{LANGS[c.lang]} · {c.loc} líneas{c.online ? " · online" : ""}</span>
        <span className={"chip q-" + c.quadrant}>{QUADRANTS[c.quadrant].label}</span>
      </button>
    );
  };
  return (
    <div className="stack">
      <p className="muted small">
        Orden sugerido: primero lo que no depende de nada (servicios compartidos), después quienes los usan. Lo complejo va una
        ola más tarde para llegar con las pruebas de equivalencia armadas. Dentro de cada ola, de menor a mayor riesgo. Los jobs se
        pasan a la nube cuando migró su último programa.
      </p>
      <div className="waves">
        {report.waves.map((w) => (
          <section key={w.n} className="wave">
            <header>
              <h3>Ola {w.n}</h3>
              <span className="muted small">{w.components.length} {w.components.length === 1 ? "programa" : "programas"} · {w.loc} líneas</span>
            </header>
            {w.components.map(card)}
            {w.data.length > 0 && (
              <div className="small"><span className="muted">Se convierten: </span>{w.data.map((n) => <button key={n} className="chip link mono" onClick={() => onSelect(n)}>{n}</button>)}</div>
            )}
            {w.jobs.length > 0 && (
              <div className="small"><span className="muted">Pasan a Workflows / Cloud Run Jobs: </span>{w.jobs.map((n) => <button key={n} className="chip link mono" onClick={() => onSelect(n)}>{n}</button>)}</div>
            )}
          </section>
        ))}
        {dead.length > 0 && (
          <section className="wave retire">
            <header>
              <h3>No migrar</h3>
              <span className="muted small">{dead.length} sin uso · {dead.reduce((a, c) => a + c.loc, 0)} líneas</span>
            </header>
            {dead.map((c) => card(c.name))}
          </section>
        )}
      </div>
    </div>
  );
}
