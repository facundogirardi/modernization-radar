// Package radar analiza un portfolio de fuentes mainframe (Natural, COBOL, JCL) y arma un
// plan de modernización: inventario, dependencias, linaje de datos, puntajes de complejidad
// y acoplamiento, recomendación por componente y orden de migración en olas.
package radar

// Lenguajes.
const (
	LangNatural = "natural"
	LangCOBOL   = "cobol"
	LangJCL     = "jcl"
)

// Tipos de componente.
const (
	KindProgram    = "programa"
	KindSubprogram = "subprograma"
	KindSubroutine = "subrutina"
	KindJob        = "job"
	KindCopy       = "copy"
	KindDataArea   = "area-datos"
	KindMap        = "mapa"
)

// Recomendaciones (cuadrantes del radar).
const (
	QMigrate   = "migrar"       // baja complejidad, bajo acoplamiento
	QWrap      = "envolver"     // simple pero muchos dependen de él
	QRedesign  = "redisenar"    // complejo pero aislado
	QCore      = "nucleo"       // complejo y acoplado
	QRetire    = "retirar"      // nadie lo usa
	QOrchestr  = "orquestar"    // jobs
	QWithUsers = "con-usuarios" // copys y áreas de datos: se convierten con quien los usa
)

// File es un archivo fuente de entrada.
type File struct {
	Name string
	Data []byte
}

// Component es un programa, job, copy o área de datos.
type Component struct {
	Name   string `json:"name"`
	Lang   string `json:"lang"`
	Kind   string `json:"kind"`
	File   string `json:"file"`
	Online bool   `json:"online"`

	LOC          int `json:"loc"`
	Cyclomatic   int `json:"cyclomatic"`
	GoTo         int `json:"goto"`
	Alter        int `json:"alter"`
	Redefines    int `json:"redefines"`
	PerformThru  int `json:"perform_thru"`
	DynamicCalls int `json:"dynamic_calls"`
	Steps        int `json:"steps,omitempty"`

	Calls    []string `json:"calls"`    // componentes que invoca (resueltos)
	External []string `json:"external"` // invocaciones a componentes no incluidos
	Uses     []string `json:"uses"`     // copys, áreas de datos, mapas
	Runs     []string `json:"runs"`     // job → programas que ejecuta
	Reads    []string `json:"reads"`    // datos que lee
	Writes   []string `json:"writes"`   // datos que escribe
	Callers  []string `json:"callers"`  // quién lo invoca (programas y jobs)
	UsedBy   []string `json:"used_by"`  // quién usa este copy/área

	FanIn      int `json:"fan_in"`
	FanOut     int `json:"fan_out"`
	SharedData int `json:"shared_data"`
	Complexity int `json:"complexity"` // 0-100
	Coupling   int `json:"coupling"`   // 0-100
	Risk       int `json:"risk"`       // 0-100

	Entry          bool     `json:"entry"` // punto de entrada online sin llamadores
	Dead           bool     `json:"dead"`
	Quadrant       string   `json:"quadrant"`
	Wave           int      `json:"wave"`
	Effort         string   `json:"effort"` // S, M, L, XL (relativo)
	Reasons        []string `json:"reasons"`
	Recommendation string   `json:"recommendation"`

	// Datos internos del parser, no se exportan.
	aliases    []string
	workReads  []int
	workWrites []int
	fileModes  map[string]string // archivo lógico COBOL → ddname|modo
	usesFull   []string
}

// Dataset es un archivo, tabla o archivo ADABAS.
type Dataset struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"` // adabas, db2, vsam, archivo
	Readers []string `json:"readers"`
	Writers []string `json:"writers"`
}

// Wave es una ola del plan de migración.
type Wave struct {
	N          int      `json:"n"`
	Components []string `json:"components"`
	Jobs       []string `json:"jobs"`
	Data       []string `json:"data"` // copys/áreas que se convierten en esta ola
	LOC        int      `json:"loc"`
}

// Summary resume el análisis.
type Summary struct {
	Files      int            `json:"files"`
	Components int            `json:"components"`
	Programs   int            `json:"programs"`
	Jobs       int            `json:"jobs"`
	LOC        int            `json:"loc"`
	ByLang     map[string]int `json:"by_lang"`
	ByKind     map[string]int `json:"by_kind"`
	ByQuadrant map[string]int `json:"by_quadrant"`
	Waves      int            `json:"waves"`
	Datasets   int            `json:"datasets"`
	DeadLOC    int            `json:"dead_loc"`
	ReadyPct   int            `json:"ready_pct"` // % de líneas en "migrar"
	External   []string       `json:"external"`
}

// Report es el resultado completo.
type Report struct {
	Summary    Summary           `json:"summary"`
	Components []*Component      `json:"components"`
	Datasets   []*Dataset        `json:"datasets"`
	Waves      []Wave            `json:"waves"`
	Warnings   []string          `json:"warnings"`
	Sources    map[string]string `json:"sources,omitempty"`
}
