import { type Report, KINDS, LANGS, QUADRANTS, dsLabel } from "./types";

function download(name: string, type: string, data: string) {
  const url = URL.createObjectURL(new Blob([data], { type }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function exportJSON(r: Report) {
  const { sources: _omit, ...rest } = r;
  download("radar.json", "application/json", JSON.stringify(rest, null, 2));
}

const csvCell = (v: string | number) => {
  const s = String(v);
  return /[",;\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
};

export function exportCSV(r: Report) {
  const head = ["nombre", "lenguaje", "tipo", "archivo", "online", "lineas", "ciclomatica", "complejidad", "acoplamiento", "riesgo", "recomendacion", "ola", "esfuerzo", "lo_invocan", "invoca", "lee", "escribe"];
  const rows = r.components.map((c) =>
    [c.name, LANGS[c.lang], KINDS[c.kind], c.file, c.online ? "si" : "no", c.loc, c.cyclomatic, c.complexity, c.coupling, c.risk, QUADRANTS[c.quadrant].label, c.wave || "", c.effort, c.callers.join(" "), c.calls.join(" "), c.reads.map(dsLabel).join(" "), c.writes.map(dsLabel).join(" ")].map(csvCell).join(","),
  );
  // BOM para que Excel lo abra en UTF-8.
  download("radar-inventario.csv", "text/csv", "﻿" + [head.join(","), ...rows].join("\r\n"));
}

export function exportMarkdown(r: Report, title: string) {
  const by = new Map(r.components.map((c) => [c.name, c]));
  const s = r.summary;
  const out: string[] = [];
  out.push(`# Plan de modernización: ${title}`, "");
  out.push(`Generado con modernization-radar el ${new Date().toLocaleDateString("es-AR")}.`, "");
  out.push("## Resumen", "");
  out.push(`- ${s.programs} programas y ${s.jobs} jobs, ${s.loc.toLocaleString("es-AR")} líneas en total.`);
  out.push(`- ${s.ready_pct}% del código está listo para migrar con bajo riesgo.`);
  out.push(`- ${s.by_quadrant["retirar"] ?? 0} componentes sin uso (${s.dead_loc} líneas de programas) se pueden retirar en lugar de migrar.`);
  out.push(`- ${s.waves} olas de migración.`, "");
  for (const w of r.waves) {
    out.push(`## Ola ${w.n} (${w.loc} líneas)`, "");
    out.push("| Componente | Lenguaje | Recomendación | Esfuerzo | Por qué |", "|---|---|---|---|---|");
    for (const n of w.components) {
      const c = by.get(n)!;
      out.push(`| ${c.name} | ${LANGS[c.lang]} | ${QUADRANTS[c.quadrant].label} | ${c.effort} | ${c.reasons.slice(0, 2).join("; ")} |`);
    }
    if (w.data.length) out.push("", `Se convierten en esta ola: ${w.data.join(", ")}.`);
    if (w.jobs.length) out.push("", `Jobs que pasan a Cloud Workflows / Cloud Run Jobs: ${w.jobs.join(", ")}.`);
    out.push("");
  }
  const dead = r.components.filter((c) => c.dead);
  if (dead.length) {
    out.push("## Retirar (no migrar)", "");
    for (const c of dead) out.push(`- **${c.name}** (${LANGS[c.lang]}, ${c.loc} líneas): ${c.reasons[0] ?? ""}`);
    out.push("");
  }
  out.push("## Estrategias", "");
  for (const q of ["migrar", "envolver", "redisenar", "nucleo", "retirar"] as const) out.push(`- **${QUADRANTS[q].label}**: ${QUADRANTS[q].hint}`);
  download("plan-modernizacion.md", "text/markdown", out.join("\n") + "\n");
}
