package radar

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	natLineNo    = regexp.MustCompile(`^\d{4}\s?`)
	natCallnat   = regexp.MustCompile(`\bCALLNAT\s+'([^']+)'`)
	natCallnatV  = regexp.MustCompile(`\bCALLNAT\s+[#A-Z]`)
	natFetch     = regexp.MustCompile(`\bFETCH\s+(?:RETURN\s+|REPEAT\s+)?'([^']+)'`)
	natPerform   = regexp.MustCompile(`\bPERFORM\s+([A-Z0-9#\-]+)`)
	natDefSub    = regexp.MustCompile(`\bDEFINE\s+(?:SUBROUTINE\s+)?([A-Z0-9#\-]+)`)
	natSubName   = regexp.MustCompile(`\bDEFINE\s+SUBROUTINE\s+([A-Z0-9#\-]+)`)
	natInclude   = regexp.MustCompile(`(?m)^\s*INCLUDE\s+([A-Z0-9#\-]+)`)
	natUsing     = regexp.MustCompile(`\b(?:LOCAL|PARAMETER|GLOBAL)\s+USING\s+([A-Z0-9#\-]+)`)
	natMap       = regexp.MustCompile(`\b(?:INPUT|WRITE)\b[^\n]*?\bUSING\s+MAP\s+'([^']+)'`)
	natOnline    = regexp.MustCompile(`(?m)^\s*(?:INPUT|REINPUT)\b|\bUSING\s+MAP\b|\bSET\s+KEY\b`)
	natView      = regexp.MustCompile(`(?m)^\s*\d+\s+([A-Z0-9#\-]+)\s+VIEW\s+(?:OF\s+)?([A-Z0-9\-]+)`)
	natDBRead    = regexp.MustCompile(`\b(READ|FIND|HISTOGRAM|GET)\b((?:\s+(?:MULTI-FETCH|NUMBER|FIRST|UNIQUE|PHYSICAL|LOGICAL|ALL|\(\s*[#A-Z0-9]+\s*\)))*)\s+([A-Z0-9#\-]+)`)
	natStore     = regexp.MustCompile(`\bSTORE\s+(?:RECORD\s+)?(?:IN\s+)?(?:FILE\s+)?([A-Z0-9#\-]+)`)
	natUpdate    = regexp.MustCompile(`(?m)^\s*(?:UPDATE|DELETE)\b`)
	natWorkRead  = regexp.MustCompile(`\bREAD\s+WORK\s+(?:FILE\s+)?(\d+)`)
	natWorkWrite = regexp.MustCompile(`\bWRITE\s+WORK\s+(?:FILE\s+)?(\d+)`)
	natDefData   = regexp.MustCompile(`(?s)\bDEFINE\s+DATA\b.*?\bEND-DEFINE\b`)
	natParam     = regexp.MustCompile(`(?m)\bDEFINE\s+DATA\s+PARAMETER\b|^\s*PARAMETER\b`)
	literals     = regexp.MustCompile(`'[^']*'|"[^"]*"`)
	tokenRE      = regexp.MustCompile(`[A-Z0-9#@$][A-Z0-9#@$\-]*`)
)

var natExtKind = map[string]string{
	"NSP": KindProgram, "NSN": KindSubprogram, "NSS": KindSubroutine, "NSL": KindDataArea,
	"NSA": KindDataArea, "NSG": KindDataArea, "NSC": KindCopy, "NSM": KindMap, "NSH": KindProgram,
}

// natClean quita números de línea y comentarios y pasa a mayúsculas. Devuelve el texto y las líneas de código.
func natClean(src string) (string, int) {
	var b strings.Builder
	loc := 0
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		line = natLineNo.ReplaceAllString(line, "")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "*") {
			continue
		}
		if i := strings.Index(line, "/*"); i >= 0 {
			line = line[:i]
			if strings.TrimSpace(line) == "" {
				continue
			}
		}
		loc++
		b.WriteString(strings.ToUpper(line))
		b.WriteByte('\n')
	}
	return b.String(), loc
}

func parseNatural(name, ext, src string) *Component {
	text, loc := natClean(src)
	c := &Component{Name: name, Lang: LangNatural, File: name, LOC: loc, fileModes: map[string]string{}}
	code := natDefData.ReplaceAllString(text, "")
	codeLines := 0
	for _, l := range strings.Split(code, "\n") {
		if t := strings.TrimSpace(l); t != "" && t != "END" && t != "END." {
			codeLines++
		}
	}
	switch {
	case natExtKind[ext] != "":
		c.Kind = natExtKind[ext]
	case codeLines == 0 && strings.Contains(text, "END-DEFINE"):
		c.Kind = KindDataArea
	case natSubName.MatchString(code) && strings.HasPrefix(strings.TrimSpace(code), "DEFINE SUBROUTINE"):
		c.Kind = KindSubroutine
	case natParam.MatchString(text):
		c.Kind = KindSubprogram
	default:
		c.Kind = KindProgram
	}
	if c.Kind == KindDataArea || c.Kind == KindMap {
		return c
	}
	if c.Kind == KindSubroutine {
		for _, m := range natSubName.FindAllStringSubmatch(code, -1) {
			c.aliases = append(c.aliases, m[1])
		}
	}

	internal := map[string]bool{}
	for _, m := range natDefSub.FindAllStringSubmatch(code, -1) {
		internal[m[1]] = true
	}
	for _, m := range natCallnat.FindAllStringSubmatch(text, -1) {
		c.Calls = appendU(c.Calls, m[1])
	}
	c.DynamicCalls = len(natCallnatV.FindAllString(literals.ReplaceAllString(text, "''"), -1))
	if c.DynamicCalls < 0 {
		c.DynamicCalls = 0
	}
	for _, m := range natFetch.FindAllStringSubmatch(text, -1) {
		c.Calls = appendU(c.Calls, m[1])
	}
	for _, m := range natPerform.FindAllStringSubmatch(code, -1) {
		if !internal[m[1]] {
			c.Calls = appendU(c.Calls, m[1])
		}
	}
	for _, m := range natInclude.FindAllStringSubmatch(text, -1) {
		c.Uses = appendU(c.Uses, m[1])
	}
	for _, m := range natUsing.FindAllStringSubmatch(text, -1) {
		c.Uses = appendU(c.Uses, m[1])
	}
	for _, m := range natMap.FindAllStringSubmatch(text, -1) {
		c.Uses = appendU(c.Uses, m[1])
	}
	c.Online = natOnline.MatchString(literals.ReplaceAllString(code, "''"))

	views := map[string]string{}
	for _, m := range natView.FindAllStringSubmatch(text, -1) {
		views[m[1]] = m[2]
	}
	loops := 0
	for _, m := range natDBRead.FindAllStringSubmatch(code, -1) {
		if ddm, ok := views[m[3]]; ok {
			c.Reads = appendU(c.Reads, "ADABAS:"+ddm)
			if m[1] != "GET" {
				loops++
			}
		}
	}
	for _, m := range natStore.FindAllStringSubmatch(code, -1) {
		if ddm, ok := views[m[1]]; ok {
			c.Writes = appendU(c.Writes, "ADABAS:"+ddm)
		}
	}
	if natUpdate.MatchString(code) {
		for _, r := range c.Reads {
			c.Writes = appendU(c.Writes, r)
		}
	}
	for _, m := range natWorkRead.FindAllStringSubmatch(code, -1) {
		n, _ := strconv.Atoi(m[1])
		c.workReads = appendInt(c.workReads, n)
	}
	for _, m := range natWorkWrite.FindAllStringSubmatch(code, -1) {
		n, _ := strconv.Atoi(m[1])
		c.workWrites = appendInt(c.workWrites, n)
	}

	toks := tokenRE.FindAllString(literals.ReplaceAllString(code, "''"), -1)
	c.Cyclomatic = 1 + loops + countTokens(toks, "IF", "WHEN", "VALUE", "FOR", "UNTIL", "WHILE", "AND", "OR", "BREAK")
	return c
}

func countTokens(toks []string, words ...string) int {
	set := map[string]bool{}
	for _, w := range words {
		set[w] = true
	}
	n := 0
	for _, t := range toks {
		if set[t] {
			n++
		}
	}
	return n
}

func appendU(s []string, v string) []string {
	v = strings.ToUpper(strings.TrimSpace(v))
	if v == "" {
		return s
	}
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

func appendInt(s []int, v int) []int {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}
