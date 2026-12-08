package radar

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// Umbral de los cuadrantes (0-100).
const threshold = 50

var (
	sniffJCL     = regexp.MustCompile(`(?m)^//[A-Z0-9$#@]{1,8}\s+JOB\b`)
	sniffCOBOL   = regexp.MustCompile(`(?i)\b(IDENTIFICATION|PROCEDURE)\s+DIVISION\b`)
	sniffCopy    = regexp.MustCompile(`(?im)^[ 0-9]{0,6}\s*\d{2}\s+[A-Z0-9\-]+.*\bPIC(TURE)?\b`)
	sniffNatural = regexp.MustCompile(`(?im)\bEND-DEFINE\b|\bCALLNAT\b|^\s*(\d{4}\s+)?DEFINE\s+DATA\b`)
)

var cobolExt = map[string]bool{"CBL": true, "COB": true, "COBOL": true, "CPY": true, "COPY": true}
var jclExt = map[string]bool{"JCL": true, "JOB": true, "CNTL": true, "PROC": true}

// Detect devuelve el lenguaje de un archivo, o "" si no lo reconoce.
func Detect(name string, data []byte) string {
	e := ext(name)
	switch {
	case jclExt[e]:
		return LangJCL
	case cobolExt[e]:
		return LangCOBOL
	case natExtKind[e] != "" || e == "NAT":
		return LangNatural
	}
	s := string(data)
	switch {
	case sniffJCL.MatchString(strings.ToUpper(s)):
		return LangJCL
	case sniffCOBOL.MatchString(s):
		return LangCOBOL
	case sniffNatural.MatchString(s):
		return LangNatural
	case sniffCopy.MatchString(s):
		return LangCOBOL
	}
	return ""
}

// Analyze procesa los archivos y arma el reporte.
func Analyze(files []File) *Report {
	r := &Report{}
	var comps []*Component
	var jobs []*parsedJob
	for _, f := range files {
		if bytes.IndexByte(f.Data, 0) >= 0 {
			r.Warnings = append(r.Warnings, f.Name+": archivo binario, se ignora")
			continue
		}
		src := string(f.Data)
		switch Detect(f.Name, f.Data) {
		case LangJCL:
			pj := parseJCL(f.Name, src)
			jobs = append(jobs, pj)
			comps = append(comps, pj.c)
		case LangCOBOL:
			c := parseCOBOL(stem(f.Name), src)
			c.File = f.Name
			comps = append(comps, c)
		case LangNatural:
			c := parseNatural(stem(f.Name), ext(f.Name), src)
			c.File = f.Name
			comps = append(comps, c)
		default:
			r.Warnings = append(r.Warnings, f.Name+": no se reconoce como Natural, COBOL ni JCL")
			continue
		}
		r.Summary.Files++
	}

	// Índice por nombre (y alias de subrutinas externas de Natural).
	idx := map[string]*Component{}
	for _, c := range comps {
		if prev, ok := idx[c.Name]; ok {
			r.Warnings = append(r.Warnings, fmt.Sprintf("%s aparece en %s y en %s: se usa el primero", c.Name, prev.File, c.File))
			continue
		}
		idx[c.Name] = c
		for _, a := range c.aliases {
			if _, ok := idx[a]; !ok {
				idx[a] = c
			}
		}
	}

	// Resolver invocaciones y usos.
	for _, c := range comps {
		var calls []string
		for _, n := range c.Calls {
			if t, ok := idx[n]; ok && t != c {
				calls = appendU(calls, t.Name)
				t.Callers = appendU(t.Callers, c.Name)
			} else if !ok {
				c.External = appendU(c.External, n)
			}
		}
		c.Calls = calls
		var uses []string
		for _, n := range c.Uses {
			if t, ok := idx[n]; ok {
				uses = appendU(uses, t.Name)
				t.UsedBy = appendU(t.UsedBy, c.Name)
			}
		}
		c.usesFull = c.Uses
		c.Uses = uses
	}

	// Jobs: programas que corren y datasets por DD.
	ds := map[string]*Dataset{}
	touch := func(name, comp string, write bool) {
		d := ds[name]
		if d == nil {
			d = &Dataset{Name: name, Kind: datasetKind(name)}
			ds[name] = d
		}
		if write {
			d.Writers = appendU(d.Writers, comp)
		} else {
			d.Readers = appendU(d.Readers, comp)
		}
	}
	for _, pj := range jobs {
		job := pj.c
		var runs []string
		for _, st := range pj.steps {
			used := map[string]bool{}
			for _, pn := range st.Programs {
				p, ok := idx[pn]
				if !ok {
					job.External = appendU(job.External, pn)
					continue
				}
				runs = appendU(runs, p.Name)
				p.Callers = appendU(p.Callers, job.Name)
				for dd, ref := range st.DDs {
					if st.Natural {
						n, ok := workFileDD(dd)
						if !ok {
							continue
						}
						if containsInt(p.workReads, n) {
							p.Reads = appendU(p.Reads, ref.DSN)
							used[dd] = true
						}
						if containsInt(p.workWrites, n) {
							p.Writes = appendU(p.Writes, ref.DSN)
							used[dd] = true
						}
						continue
					}
					mode, ok := p.fileModes[dd]
					if !ok {
						continue
					}
					used[dd] = true
					if mode == "INPUT" || mode == "I-O" {
						p.Reads = appendU(p.Reads, ref.DSN)
					}
					if mode != "INPUT" {
						p.Writes = appendU(p.Writes, ref.DSN)
					}
				}
			}
			// Lo que no se atribuye a un programa (utilitarios, sort) queda en el job.
			for dd, ref := range st.DDs {
				if used[dd] {
					continue
				}
				if ref.Disp == "NEW" || ref.Disp == "MOD" {
					job.Writes = appendU(job.Writes, ref.DSN)
				} else {
					job.Reads = appendU(job.Reads, ref.DSN)
				}
			}
		}
		job.Runs = runs
	}
	for _, c := range comps {
		for _, n := range c.Reads {
			touch(n, c.Name, false)
		}
		for _, n := range c.Writes {
			touch(n, c.Name, true)
		}
	}
	for _, d := range ds {
		sort.Strings(d.Readers)
		sort.Strings(d.Writers)
		r.Datasets = append(r.Datasets, d)
	}
	sort.Slice(r.Datasets, func(i, j int) bool { return r.Datasets[i].Name < r.Datasets[j].Name })

	hasJobs := len(jobs) > 0
	for _, c := range comps {
		score(c, ds)
		classify(c, hasJobs)
	}
	r.Components = comps
	plan(r, idx)
	for _, c := range comps {
		explain(c, ds)
		sort.Strings(c.Callers)
		sort.Strings(c.UsedBy)
		for _, e := range c.External {
			r.Summary.External = appendU(r.Summary.External, e)
		}
	}
	sort.Strings(r.Summary.External)
	sort.Slice(comps, func(i, j int) bool {
		if comps[i].Wave != comps[j].Wave {
			return comps[i].Wave < comps[j].Wave
		}
		return comps[i].Name < comps[j].Name
	})
	summarize(r)
	nonNil(r)
	return r
}

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func datasetKind(name string) string {
	switch {
	case strings.HasPrefix(name, "ADABAS:"):
		return "adabas"
	case strings.HasPrefix(name, "DB2:"):
		return "db2"
	case strings.HasPrefix(name, "VSAM:"):
		return "vsam"
	}
	return "archivo"
}

func isCode(c *Component) bool {
	return c.Kind == KindProgram || c.Kind == KindSubprogram || c.Kind == KindSubroutine
}

// saturate lleva un valor no negativo a 0-100 con rendimientos decrecientes.
func saturate(x, scale float64) int {
	return int(math.Round(100 * (1 - math.Exp(-x/scale))))
}

func score(c *Component, ds map[string]*Dataset) {
	c.FanIn = len(c.Callers) + len(c.UsedBy)
	c.FanOut = len(c.Calls) + len(c.External) + len(c.Runs)
	for _, n := range append(append([]string{}, c.Reads...), c.Writes...) {
		d := ds[n]
		others := map[string]bool{}
		for _, x := range append(append([]string{}, d.Readers...), d.Writers...) {
			if x != c.Name {
				others[x] = true
			}
		}
		if len(others) > 0 && len(d.Writers) > 0 {
			c.SharedData++
		}
	}
	// SharedData puede contar dos veces un dataset leído y escrito: se acota.
	if n := len(uniq(append(append([]string{}, c.Reads...), c.Writes...))); c.SharedData > n {
		c.SharedData = n
	}
	online := 0.0
	if c.Online {
		online = 2
	}
	rawK := 2*float64(c.FanIn) + float64(c.FanOut) + 1.5*float64(c.SharedData) + online + 0.3*float64(len(c.Uses))
	rawC := float64(c.Cyclomatic-1) + float64(c.LOC)/25 + 3*float64(c.GoTo) + 6*float64(c.Alter) +
		1.5*float64(c.Redefines) + 3*float64(c.DynamicCalls) + 2*float64(c.PerformThru)
	if c.Kind == KindJob {
		rawC = float64(c.Steps)*2 + float64(c.Cyclomatic-1)
	}
	c.Coupling = saturate(rawK, 10)
	c.Complexity = saturate(math.Max(rawC, 0), 35)
	c.Risk = (c.Coupling + c.Complexity) / 2
	pts := float64(c.LOC) * (1 + float64(c.Complexity)/50) / 100
	switch {
	case c.Kind == KindJob || !isCode(c):
		c.Effort = ""
	case pts < 1.5:
		c.Effort = "S"
	case pts < 4:
		c.Effort = "M"
	case pts < 9:
		c.Effort = "L"
	default:
		c.Effort = "XL"
	}
}

func uniq(s []string) []string {
	var out []string
	for _, x := range s {
		out = appendU(out, x)
	}
	return out
}

func classify(c *Component, hasJobs bool) {
	switch {
	case c.Kind == KindJob:
		c.Quadrant = QOrchestr
		return
	case !isCode(c):
		if len(c.UsedBy) == 0 {
			c.Dead, c.Quadrant = true, QRetire
		} else {
			c.Quadrant = QWithUsers
		}
		return
	}
	if len(c.Callers) == 0 {
		switch {
		case c.Online && c.Kind == KindProgram:
			c.Entry = true
		case c.Kind == KindProgram && !hasJobs:
			c.Entry = true // sin JCL no se puede saber si corre en batch
		default:
			c.Dead = true
		}
	}
	switch {
	case c.Dead:
		c.Quadrant = QRetire
	case c.Complexity < threshold && c.Coupling < threshold:
		c.Quadrant = QMigrate
	case c.Complexity < threshold:
		c.Quadrant = QWrap
	case c.Coupling < threshold:
		c.Quadrant = QRedesign
	default:
		c.Quadrant = QCore
	}
}

// plan asigna olas: primero lo que no depende de nada (hojas), después quienes los usan.
// Los ciclos de llamadas se migran juntos. Los jobs se pasan cuando su último programa migró.
func plan(r *Report, idx map[string]*Component) {
	var nodes []*Component
	for _, c := range r.Components {
		if isCode(c) && !c.Dead {
			nodes = append(nodes, c)
		}
	}
	// Tarjan para componentes fuertemente conexas.
	index, low, onStack := map[string]int{}, map[string]int{}, map[string]bool{}
	comp := map[string]int{}
	var stack []string
	n, sccN := 0, 0
	var visit func(c *Component)
	visit = func(c *Component) {
		index[c.Name], low[c.Name] = n, n
		n++
		stack = append(stack, c.Name)
		onStack[c.Name] = true
		for _, d := range c.Calls {
			t := idx[d]
			if t == nil || !isCode(t) || t.Dead {
				continue
			}
			if _, seen := index[t.Name]; !seen {
				visit(t)
				low[c.Name] = min(low[c.Name], low[t.Name])
			} else if onStack[t.Name] {
				low[c.Name] = min(low[c.Name], index[t.Name])
			}
		}
		if low[c.Name] == index[c.Name] {
			for {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[top] = false
				comp[top] = sccN
				if top == c.Name {
					break
				}
			}
			sccN++
		}
	}
	for _, c := range nodes {
		if _, seen := index[c.Name]; !seen {
			visit(c)
		}
	}
	// Tarjan numera las SCC en orden topológico inverso: las hojas primero.
	sccWave := make([]int, sccN)
	members := make([][]*Component, sccN)
	for _, c := range nodes {
		members[comp[c.Name]] = append(members[comp[c.Name]], c)
	}
	for s := 0; s < sccN; s++ {
		// Lo complejo va una ola después que lo simple: primero se gana experiencia y
		// se arman las pruebas de equivalencia con componentes de bajo riesgo.
		w, bump := 1, 0
		for _, c := range members[s] {
			if c.Quadrant == QRedesign || c.Quadrant == QCore {
				bump = 1
			}
		}
		for _, c := range members[s] {
			for _, d := range c.Calls {
				t := idx[d]
				if t == nil || !isCode(t) || t.Dead {
					continue
				}
				if cs := comp[t.Name]; cs != s {
					w = max(w, sccWave[cs]+1)
				}
			}
		}
		w += bump
		sccWave[s] = w
		for _, c := range members[s] {
			c.Wave = w
		}
	}
	maxW := 0
	for _, c := range nodes {
		maxW = max(maxW, c.Wave)
	}
	for _, c := range r.Components {
		switch {
		case c.Kind == KindJob:
			w := 0
			for _, p := range c.Runs {
				if t := idx[p]; t != nil {
					w = max(w, t.Wave)
				}
			}
			c.Wave = max(w, 1)
		case !isCode(c) && !c.Dead:
			w := 0
			for _, u := range c.UsedBy {
				if t := idx[u]; t != nil && t.Wave > 0 && (w == 0 || t.Wave < w) {
					w = t.Wave
				}
			}
			c.Wave = max(w, 1)
		}
		maxW = max(maxW, c.Wave)
	}
	for w := 1; w <= maxW; w++ {
		wave := Wave{N: w}
		for _, c := range r.Components {
			if c.Wave != w || c.Dead {
				continue
			}
			switch {
			case c.Kind == KindJob:
				wave.Jobs = append(wave.Jobs, c.Name)
			case isCode(c):
				wave.Components = append(wave.Components, c.Name)
				wave.LOC += c.LOC
			default:
				wave.Data = append(wave.Data, c.Name)
			}
		}
		sort.Slice(wave.Components, func(i, j int) bool {
			a, b := idx[wave.Components[i]], idx[wave.Components[j]]
			if a.Risk != b.Risk {
				return a.Risk < b.Risk
			}
			return a.Name < b.Name
		})
		sort.Strings(wave.Jobs)
		sort.Strings(wave.Data)
		if len(wave.Components)+len(wave.Jobs)+len(wave.Data) > 0 {
			r.Waves = append(r.Waves, wave)
		}
	}
}

func list(names []string, max int) string {
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:max], ", ") + fmt.Sprintf(" y %d más", len(names)-max)
}

func verb(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

var recommendations = map[string]string{
	QMigrate:   "Traducir a Go y validar con pruebas de equivalencia: mismas entradas, mismas salidas que el legacy.",
	QWrap:      "Exponer su función como API detrás de un proxy (Strangler Fig), migrar la implementación y comparar respuestas en shadow antes de cortar. Sus usuarios no se enteran.",
	QRedesign:  "Reescribir a partir de las reglas de negocio y casos de prueba: traducirlo línea a línea arrastraría la complejidad. Está aislado, así que el riesgo de cambiarlo es bajo.",
	QCore:      "Primero envolverlo con una API para cortar el acoplamiento; después rediseñarlo por partes, con shadow traffic y canary.",
	QRetire:    "Confirmar con logs de ejecución (SMF / estadísticas de Natural) que no se usa y darlo de baja. No migrarlo.",
	QOrchestr:  "Pasar la orquestación a Cloud Workflows / Cloud Run Jobs cuando estén migrados los programas que ejecuta.",
	QWithUsers: "Convertirlo a structs Go junto con el primer programa que lo usa.",
}

func explain(c *Component, ds map[string]*Dataset) {
	var rs []string
	add := func(format string, a ...any) { rs = append(rs, fmt.Sprintf(format, a...)) }
	switch {
	case c.Dead && isCode(c):
		add("Nadie lo invoca: ningún programa ni JCL de los analizados lo llama")
	case c.Dead:
		add("Ningún programa lo usa")
	case c.Entry && c.Online:
		add("Punto de entrada online (pantallas): lo inicia el usuario, no otro programa")
	case c.Entry:
		add("Programa principal (no hay JCL en el análisis para saber qué lo ejecuta)")
	}
	if len(c.Callers) > 0 {
		add("%s %s: %s", verb(len(c.Callers), "Lo invoca", "Lo invocan"), plural(len(c.Callers), "componente", "componentes"), list(c.Callers, 4))
	}
	if len(c.UsedBy) > 0 {
		add("%s %s: %s", verb(len(c.UsedBy), "Lo usa", "Lo usan"), plural(len(c.UsedBy), "componente", "componentes"), list(c.UsedBy, 4))
	}
	if len(c.Calls) > 0 {
		add("Invoca a %s", list(c.Calls, 5))
	}
	if len(c.Runs) > 0 {
		add("Ejecuta %s en %s", list(c.Runs, 5), plural(c.Steps, "paso", "pasos"))
	}
	if len(c.External) > 0 {
		add("Depende de componentes que no están en el análisis: %s", list(c.External, 4))
	}
	for _, n := range c.Writes {
		d := ds[n]
		var others []string
		for _, x := range append(append([]string{}, d.Readers...), d.Writers...) {
			if x != c.Name {
				others = appendU(others, x)
			}
		}
		if len(others) > 0 {
			add("Escribe %s, que también usan %s", display(n), list(others, 3))
		}
	}
	if c.GoTo > 0 {
		add("%s: flujo difícil de seguir", plural(c.GoTo, "GO TO", "GO TO"))
	}
	if c.Alter > 0 {
		add("ALTER: modifica el flujo del programa mientras corre")
	}
	if c.PerformThru > 0 {
		add("%s", plural(c.PerformThru, "PERFORM THRU", "PERFORM THRU"))
	}
	if c.Redefines > 0 {
		add("%s: la misma memoria con distintos formatos", plural(c.Redefines, "REDEFINES", "REDEFINES"))
	}
	if c.DynamicCalls > 0 {
		add("%s con nombre en variable: las dependencias reales pueden ser más", plural(c.DynamicCalls, "llamada", "llamadas"))
	}
	if isCode(c) {
		add("Complejidad ciclomática %d en %s", c.Cyclomatic, plural(c.LOC, "línea", "líneas"))
	}
	if c.Online && !c.Entry {
		add("Tiene pantallas: conviene separar la lógica en una API y hacer un front nuevo")
	}
	c.Reasons = rs
	c.Recommendation = recommendations[c.Quadrant]
	if c.Online && (c.Quadrant == QMigrate || c.Quadrant == QRedesign) {
		c.Recommendation += " La pantalla se reemplaza por un front web que consume la API nueva."
	}
}

func display(n string) string {
	if i := strings.IndexByte(n, ':'); i >= 0 {
		k, v := n[:i], n[i+1:]
		switch k {
		case "DSN":
			return v
		case "ADABAS":
			return "el archivo ADABAS " + v
		case "DB2":
			return "la tabla " + v
		case "VSAM":
			return "el VSAM " + v
		}
	}
	return n
}

func summarize(r *Report) {
	s := &r.Summary
	s.ByLang, s.ByKind, s.ByQuadrant = map[string]int{}, map[string]int{}, map[string]int{}
	codeLOC, readyLOC := 0, 0
	for _, c := range r.Components {
		s.Components++
		s.ByLang[c.Lang]++
		s.ByKind[c.Kind]++
		s.ByQuadrant[c.Quadrant]++
		s.LOC += c.LOC
		if c.Kind == KindJob {
			s.Jobs++
		}
		if c.Dead {
			s.DeadLOC += c.LOC
		}
		if isCode(c) {
			s.Programs++
			codeLOC += c.LOC
			if c.Quadrant == QMigrate {
				readyLOC += c.LOC
			}
		}
	}
	if codeLOC > 0 {
		s.ReadyPct = int(math.Round(100 * float64(readyLOC) / float64(codeLOC)))
	}
	s.Waves = len(r.Waves)
	s.Datasets = len(r.Datasets)
}

// nonNil cambia listas nil por vacías para que el JSON tenga siempre arreglos.
func nonNil(r *Report) {
	z := func(s *[]string) {
		if *s == nil {
			*s = []string{}
		}
	}
	for _, c := range r.Components {
		for _, s := range []*[]string{&c.Calls, &c.External, &c.Uses, &c.Runs, &c.Reads, &c.Writes, &c.Callers, &c.UsedBy, &c.Reasons} {
			z(s)
		}
	}
	for _, d := range r.Datasets {
		z(&d.Readers)
		z(&d.Writers)
	}
	for i := range r.Waves {
		z(&r.Waves[i].Components)
		z(&r.Waves[i].Jobs)
		z(&r.Waves[i].Data)
	}
	z(&r.Warnings)
	z(&r.Summary.External)
	if r.Components == nil {
		r.Components = []*Component{}
	}
	if r.Datasets == nil {
		r.Datasets = []*Dataset{}
	}
	if r.Waves == nil {
		r.Waves = []Wave{}
	}
}
