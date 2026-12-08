export type Quadrant = "migrar" | "envolver" | "redisenar" | "nucleo" | "retirar" | "orquestar" | "con-usuarios";

export interface Component {
  name: string;
  lang: "natural" | "cobol" | "jcl";
  kind: string;
  file: string;
  online: boolean;
  loc: number;
  cyclomatic: number;
  goto: number;
  alter: number;
  redefines: number;
  perform_thru: number;
  dynamic_calls: number;
  steps?: number;
  calls: string[];
  external: string[];
  uses: string[];
  runs: string[];
  reads: string[];
  writes: string[];
  callers: string[];
  used_by: string[];
  fan_in: number;
  fan_out: number;
  shared_data: number;
  complexity: number;
  coupling: number;
  risk: number;
  entry: boolean;
  dead: boolean;
  quadrant: Quadrant;
  wave: number;
  effort: string;
  reasons: string[];
  recommendation: string;
}

export interface Dataset {
  name: string;
  kind: string;
  readers: string[];
  writers: string[];
}

export interface Wave {
  n: number;
  components: string[];
  jobs: string[];
  data: string[];
  loc: number;
}

export interface Summary {
  files: number;
  components: number;
  programs: number;
  jobs: number;
  loc: number;
  by_lang: Record<string, number>;
  by_kind: Record<string, number>;
  by_quadrant: Record<string, number>;
  waves: number;
  datasets: number;
  dead_loc: number;
  ready_pct: number;
  external: string[];
}

export interface Report {
  summary: Summary;
  components: Component[];
  datasets: Dataset[];
  waves: Wave[];
  warnings: string[];
  sources?: Record<string, string>;
}

export const QUADRANTS: Record<Quadrant, { label: string; short: string; hint: string }> = {
  migrar: { label: "Migrar ya", short: "Migrar", hint: "Simple y poco acoplado: traducir y validar con pruebas de equivalencia." },
  envolver: { label: "Envolver con API", short: "Envolver", hint: "Simple pero muchos dependen de él: API + proxy Strangler Fig, migrar detrás." },
  redisenar: { label: "Rediseñar", short: "Rediseñar", hint: "Complejo pero aislado: reescribir desde reglas de negocio y casos de prueba." },
  nucleo: { label: "Núcleo crítico", short: "Núcleo", hint: "Complejo y acoplado: envolver primero, rediseñar por partes con shadow traffic." },
  retirar: { label: "Retirar", short: "Retirar", hint: "Nadie lo usa: confirmar con logs de ejecución y dar de baja." },
  orquestar: { label: "Orquestación", short: "Job", hint: "Pasa a Cloud Workflows / Cloud Run Jobs cuando migran sus programas." },
  "con-usuarios": { label: "Con sus usuarios", short: "Datos", hint: "Copy o área de datos: se convierte con el primer programa que lo usa." },
};

export const LANGS: Record<string, string> = { natural: "Natural", cobol: "COBOL", jcl: "JCL" };

export const KINDS: Record<string, string> = {
  programa: "Programa",
  subprograma: "Subprograma",
  subrutina: "Subrutina",
  job: "Job",
  copy: "Copy",
  "area-datos": "Área de datos",
  mapa: "Mapa",
};

export const isCode = (c: Component) => c.kind === "programa" || c.kind === "subprograma" || c.kind === "subrutina";

export function dsLabel(n: string): string {
  const i = n.indexOf(":");
  return i >= 0 ? n.slice(i + 1) : n;
}
