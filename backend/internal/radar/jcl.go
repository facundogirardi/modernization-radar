package radar

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/facundogirardi/mainframe-data-mcp/jcl"
)

// jobStep es un paso de un job con los programas que corre y sus DDs.
type jobStep struct {
	Name     string
	Program  string   // PGM= tal cual
	Programs []string // programas de aplicación que ejecuta (Natural, DB2, COBOL)
	Natural  bool
	DDs      map[string]ddRef
}

type ddRef struct {
	DSN  string
	Disp string // NEW, OLD, SHR, MOD
}

type parsedJob struct {
	c     *Component
	steps []jobStep
}

var (
	jclRunProgram = regexp.MustCompile(`\bRUN\s+PROGRAM\s*\(\s*([A-Z0-9#@$]+)`)
	jclStepRE     = regexp.MustCompile(`^//([A-Z0-9$#@]{1,8})\s+EXEC\s`)
	jclDDRE       = regexp.MustCompile(`^//([A-Z0-9$#@]{1,8})\s+DD\s+(\*|DATA)(?:[\s,]|$)`)
	jclNatPgm     = regexp.MustCompile(`^NAT`)
	jclGDG        = regexp.MustCompile(`\([+-]?\d+\)$`)
	natNameRE     = regexp.MustCompile(`^[A-Z][A-Z0-9#\-]{0,7}$`)
)

var utilities = map[string]bool{
	"SORT": true, "DFSORT": true, "ICEMAN": true, "SYNCSORT": true, "IEBGENER": true, "ICEGENER": true,
	"IDCAMS": true, "IEFBR14": true, "IEBCOPY": true, "FTP": true, "IKJEFT01": true, "IKJEFT1B": true,
	"DSNUTILB": true, "DFSRRC00": true, "ADARUN": true, "IRXJCL": true, "IEBUPDTE": true, "DSNTIAUL": true,
}

// DDs de sistema que no son datos de negocio.
var systemDDs = map[string]bool{
	"STEPLIB": true, "JOBLIB": true, "SYSPRINT": true, "SYSOUT": true, "SYSUDUMP": true, "SYSABEND": true,
	"CMPRINT": true, "DDPRINT": true, "DDCARD": true, "SYSTSPRT": true, "SYSIN": true, "CMSYNIN": true,
	"CMOBJIN": true, "SYSTSIN": true, "DDKARTE": true, "SYSDBOUT": true, "CEEDUMP": true, "DDDRUCK": true,
}

var natStackWords = map[string]bool{"LOGON": true, "FIN": true, "END": true, "%": true, "EXECUTE": false}

// instream devuelve las líneas en línea de cada (paso, DD).
func instream(src string) map[string][]string {
	out := map[string][]string{}
	step, key := "", ""
	for _, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		line := strings.ToUpper(raw)
		if len(line) > 72 {
			line = line[:72]
		}
		if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") {
			key = ""
			if m := jclStepRE.FindStringSubmatch(line); m != nil {
				step = m[1]
			}
			if m := jclDDRE.FindStringSubmatch(line); m != nil {
				key = step + "." + m[1]
			}
			continue
		}
		if key != "" {
			out[key] = append(out[key], line)
		}
	}
	return out
}

func parseJCL(file, src string) *parsedJob {
	job := jcl.Parse(src)
	name := job.Name
	if name == "" {
		name = stem(file)
	}
	c := &Component{Name: strings.ToUpper(name), Lang: LangJCL, Kind: KindJob, File: file, fileModes: map[string]string{}}
	for _, l := range strings.Split(src, "\n") {
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "//*") {
			c.LOC++
		}
	}
	inline := instream(src)
	pj := &parsedJob{c: c}
	for _, st := range job.Steps {
		s := jobStep{Name: st.Name, Program: strings.ToUpper(st.Program), DDs: map[string]ddRef{}}
		for _, dd := range st.DDs {
			if dd.DSN == "" || strings.HasPrefix(dd.DSN, "&&") || systemDDs[dd.Name] {
				continue
			}
			s.DDs[dd.Name] = ddRef{DSN: "DSN:" + jclGDG.ReplaceAllString(strings.ToUpper(dd.DSN), ""), Disp: dd.Disp[0]}
		}
		lines := inline[st.Name+".CMSYNIN"]
		switch {
		case st.Proc != "":
			c.External = appendU(c.External, "PROC "+st.Proc)
		case s.Program == "IKJEFT01" || s.Program == "IKJEFT1B":
			for _, l := range inline[st.Name+".SYSTSIN"] {
				for _, m := range jclRunProgram.FindAllStringSubmatch(l, -1) {
					s.Programs = appendU(s.Programs, m[1])
				}
			}
		case jclNatPgm.MatchString(s.Program) && !utilities[s.Program]:
			s.Natural = true
			for _, l := range lines {
				for _, part := range strings.Split(l, ";") {
					f := strings.Fields(part)
					if len(f) == 0 || natStackWords[f[0]] || strings.HasPrefix(f[0], "*") {
						continue
					}
					if f[0] == "EXECUTE" && len(f) > 1 {
						f = f[1:]
					}
					if natNameRE.MatchString(f[0]) {
						s.Programs = appendU(s.Programs, f[0])
					}
				}
			}
		case s.Program != "" && !utilities[s.Program]:
			s.Programs = []string{s.Program}
		}
		c.Steps++
		for _, p := range s.Programs {
			c.Runs = appendU(c.Runs, p)
		}
		pj.steps = append(pj.steps, s)
	}
	c.Cyclomatic = 1 + strings.Count(strings.ToUpper(src), " COND=") + strings.Count(strings.ToUpper(src), "// IF ")
	return pj
}

// workFileDD devuelve el número de work file de Natural para un DD CMWKFnn.
func workFileDD(dd string) (int, bool) {
	if !strings.HasPrefix(dd, "CMWKF") {
		return 0, false
	}
	n, err := strconv.Atoi(dd[5:])
	return n, err == nil
}

func stem(file string) string {
	if i := strings.LastIndexAny(file, `/\`); i >= 0 {
		file = file[i+1:]
	}
	if i := strings.IndexByte(file, '.'); i > 0 {
		file = file[:i]
	}
	return strings.ToUpper(file)
}

func ext(file string) string {
	if i := strings.LastIndexByte(file, '.'); i >= 0 && i > strings.LastIndexAny(file, `/\`) {
		return strings.ToUpper(file[i+1:])
	}
	return ""
}
