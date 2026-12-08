package radar

import (
	"regexp"
	"strings"
)

var (
	cblProgramID = regexp.MustCompile(`PROGRAM-ID\.?\s+['"]?([A-Z0-9\-]+)`)
	cblCall      = regexp.MustCompile(`\bCALL\s+['"]([^'"]+)['"]`)
	cblCallVar   = regexp.MustCompile(`\bCALL\s+[A-Z]`)
	cblCopy      = regexp.MustCompile(`\bCOPY\s+['"]?([A-Z0-9\-]+)`)
	cblSelect    = regexp.MustCompile(`\bSELECT\s+(?:OPTIONAL\s+)?([A-Z0-9\-]+)\s+ASSIGN\s+(?:TO\s+)?['"]?([A-Z0-9\-]+)`)
	cblExec      = regexp.MustCompile(`(?s)\bEXEC\s+(SQL|CICS)\b(.*?)\bEND-EXEC\b`)
	sqlFrom      = regexp.MustCompile(`\b(?:FROM|JOIN)\s+([A-Z0-9_]+(?:\.[A-Z0-9_]+)?)`)
	sqlWrite     = regexp.MustCompile(`\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+([A-Z0-9_]+(?:\.[A-Z0-9_]+)?)`)
	sqlInclude   = regexp.MustCompile(`^\s*INCLUDE\s+([A-Z0-9\-]+)`)
	cicsLink     = regexp.MustCompile(`\b(?:LINK|XCTL)\s+PROGRAM\s*\(\s*['"]([^'"]+)['"]`)
	cicsRead     = regexp.MustCompile(`\b(?:READ|STARTBR|READNEXT)\s+(?:FILE|DATASET)\s*\(\s*['"]([^'"]+)['"]`)
	cicsWrite    = regexp.MustCompile(`\b(?:WRITE|REWRITE|DELETE)\s+(?:FILE|DATASET)\s*\(\s*['"]([^'"]+)['"]`)
	cblLinkage   = regexp.MustCompile(`\bLINKAGE\s+SECTION\b|\bPROCEDURE\s+DIVISION\s+USING\b`)
)

// cblClean aplica el formato fijo (columnas 7 a 72) y quita comentarios.
func cblClean(src string) (string, int) {
	var b strings.Builder
	loc := 0
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if len(line) >= 7 && isSeqArea(line[:6]) {
			if line[6] == '*' || line[6] == '/' {
				continue
			}
			line = line[7:]
			if len(line) > 65 {
				line = line[:65]
			}
		}
		if i := strings.Index(line, "*>"); i >= 0 {
			line = line[:i]
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		loc++
		b.WriteString(strings.ToUpper(line))
		b.WriteByte('\n')
	}
	return b.String(), loc
}

func isSeqArea(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && r != ' ' {
			return false
		}
	}
	return true
}

func parseCOBOL(name, src string) *Component {
	text, loc := cblClean(src)
	c := &Component{Name: name, Lang: LangCOBOL, File: name, LOC: loc, fileModes: map[string]string{}}
	if !strings.Contains(text, "DIVISION") {
		c.Kind = KindCopy
		toks := tokenRE.FindAllString(literals.ReplaceAllString(text, "''"), -1)
		c.Redefines = countTokens(toks, "REDEFINES")
		return c
	}
	if m := cblProgramID.FindStringSubmatch(text); m != nil {
		c.Name = m[1]
	}
	c.Kind = KindProgram
	if cblLinkage.MatchString(text) {
		c.Kind = KindSubprogram
	}

	// Bloques EXEC SQL / EXEC CICS.
	for _, m := range cblExec.FindAllStringSubmatch(text, -1) {
		body := m[2]
		if m[1] == "SQL" {
			if inc := sqlInclude.FindStringSubmatch(body); inc != nil {
				if inc[1] != "SQLCA" && inc[1] != "SQLDA" {
					c.Uses = appendU(c.Uses, inc[1])
				}
				continue
			}
			if strings.Contains(body, "DECLARE") && strings.Contains(body, " TABLE") {
				continue
			}
			for _, w := range sqlWrite.FindAllStringSubmatch(body, -1) {
				c.Writes = appendU(c.Writes, "DB2:"+w[1])
			}
			for _, r := range sqlFrom.FindAllStringSubmatch(body, -1) {
				if !strings.Contains(body, "DELETE FROM "+r[1]) {
					c.Reads = appendU(c.Reads, "DB2:"+r[1])
				}
			}
			continue
		}
		c.Online = true
		for _, l := range cicsLink.FindAllStringSubmatch(body, -1) {
			c.Calls = appendU(c.Calls, l[1])
		}
		for _, r := range cicsRead.FindAllStringSubmatch(body, -1) {
			c.Reads = appendU(c.Reads, "VSAM:"+r[1])
		}
		for _, w := range cicsWrite.FindAllStringSubmatch(body, -1) {
			c.Writes = appendU(c.Writes, "VSAM:"+w[1])
		}
	}
	rest := cblExec.ReplaceAllString(text, " ")

	for _, m := range cblCall.FindAllStringSubmatch(rest, -1) {
		c.Calls = appendU(c.Calls, m[1])
	}
	noLit := literals.ReplaceAllString(rest, "''")
	c.DynamicCalls = len(cblCallVar.FindAllString(noLit, -1))
	for _, m := range cblCopy.FindAllStringSubmatch(rest, -1) {
		c.Uses = appendU(c.Uses, m[1])
	}

	// Archivos: SELECT ... ASSIGN TO ddname y modos de OPEN.
	files := map[string]string{}
	for _, m := range cblSelect.FindAllStringSubmatch(rest, -1) {
		dd := m[2]
		if i := strings.LastIndex(dd, "-"); i >= 0 && i < len(dd)-1 {
			dd = dd[i+1:] // UT-S-MOVIN → MOVIN
		}
		files[m[1]] = dd
	}
	toks := tokenRE.FindAllString(noLit, -1)
	for i := 0; i < len(toks); i++ {
		if toks[i] != "OPEN" {
			continue
		}
		mode := ""
		for j := i + 1; j < len(toks); j++ {
			t := toks[j]
			if t == "INPUT" || t == "OUTPUT" || t == "I-O" || t == "EXTEND" {
				mode = t
				continue
			}
			dd, ok := files[t]
			if !ok || mode == "" {
				break
			}
			prev := c.fileModes[dd]
			if prev != "" && prev != mode {
				mode = "I-O"
			}
			c.fileModes[dd] = mode
		}
	}
	for _, dd := range files {
		if _, ok := c.fileModes[dd]; !ok {
			c.fileModes[dd] = "INPUT"
		}
	}

	c.GoTo = countTokens(toks, "GOTO")
	for i := 0; i+1 < len(toks); i++ {
		if toks[i] == "GO" && toks[i+1] == "TO" {
			c.GoTo++
		}
	}
	c.Alter = countTokens(toks, "ALTER")
	c.Redefines = countTokens(toks, "REDEFINES")
	c.PerformThru = countTokens(toks, "THRU", "THROUGH")
	proc := rest
	if i := strings.Index(rest, "PROCEDURE DIVISION"); i >= 0 {
		proc = rest[i:]
	}
	ptoks := tokenRE.FindAllString(literals.ReplaceAllString(proc, "''"), -1)
	c.Cyclomatic = 1 + countTokens(ptoks, "IF", "WHEN", "UNTIL", "AND", "OR", "SEARCH")
	return c
}
