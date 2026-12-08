package radar_test

import (
	"slices"
	"testing"

	"github.com/facundogirardi/modernization-radar/internal/radar"
	"github.com/facundogirardi/modernization-radar/internal/samples"
)

func find(t *testing.T, r *radar.Report, name string) *radar.Component {
	t.Helper()
	for _, c := range r.Components {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no está %s", name)
	return nil
}

func TestEjemploBanco(t *testing.T) {
	r := radar.Analyze(samples.Banco())
	if len(r.Warnings) > 0 {
		t.Errorf("avisos inesperados: %v", r.Warnings)
	}
	want := map[string]string{
		"PRVIEJO": radar.QRetire, "CTREPOR2": radar.QRetire, "CBLOLD99": radar.QRetire, "PRLDAOLD": radar.QRetire,
		"PRSNTASA": radar.QWrap, "CBLRUT01": radar.QWrap,
		"PRSNCUOT": radar.QMigrate, "CTSNVALI": radar.QMigrate, "PRMENU": radar.QMigrate,
		"CBLCONV1": radar.QRedesign,
		"CBLLIQ01": radar.QCore, "PRCIERRE": radar.QCore, "PRALTA": radar.QCore,
		"PRDIA01": radar.QOrchestr, "CPYMOVI": radar.QWithUsers,
	}
	for n, q := range want {
		if c := find(t, r, n); c.Quadrant != q {
			t.Errorf("%s: cuadrante %s, quiero %s (complejidad %d, acoplamiento %d)", n, c.Quadrant, q, c.Complexity, c.Coupling)
		}
	}
	// Resolución de nombres: subrutina externa por alias y FETCH desde el menú.
	if c := find(t, r, "PRSUBFEC"); !slices.Contains(c.Callers, "PRCALINT") || !slices.Contains(c.Callers, "PRCIERRE") {
		t.Errorf("PRSUBFEC callers = %v", c.Callers)
	}
	if c := find(t, r, "PRMENU"); !slices.Equal(c.Calls, []string{"PRCONSU", "PRALTA"}) || !c.Online || !c.Entry {
		t.Errorf("PRMENU = %+v", c)
	}
	// JCL: Natural vía CMSYNIN, DB2 vía IKJEFT01 RUN PROGRAM, COBOL vía PGM=.
	if c := find(t, r, "PRMES01"); !slices.Equal(c.Runs, []string{"PRCIERRE", "CBLESTAD"}) {
		t.Errorf("PRMES01 runs = %v", c.Runs)
	}
	// Linaje: work file 2 de PRCALINT → DD MOVIN de CBLLIQ01 (GDG normalizado).
	var interes *radar.Dataset
	for _, d := range r.Datasets {
		if d.Name == "DSN:PROD.PRE.INTERES" {
			interes = d
		}
	}
	if interes == nil || !slices.Equal(interes.Writers, []string{"PRCALINT"}) || !slices.Equal(interes.Readers, []string{"CBLLIQ01"}) {
		t.Errorf("linaje de PROD.PRE.INTERES = %+v", interes)
	}
	c := find(t, r, "CBLLIQ01")
	if c.GoTo != 8 || c.PerformThru != 4 || !slices.Contains(c.Uses, "CPYMOVI") {
		t.Errorf("CBLLIQ01 = goto %d thru %d uses %v", c.GoTo, c.PerformThru, c.Uses)
	}
	if c := find(t, r, "CBLCONV1"); c.Alter != 1 || c.DynamicCalls != 1 {
		t.Errorf("CBLCONV1 alter %d dyn %d", c.Alter, c.DynamicCalls)
	}
	if c := find(t, r, "CBLONL01"); !c.Online || !slices.Contains(c.Calls, "CBLRUT01") || !slices.Contains(c.Reads, "VSAM:CTAVSAM") {
		t.Errorf("CBLONL01 = %+v", c)
	}
	if c := find(t, r, "CBLESTAD"); !slices.Contains(c.Writes, "DB2:PRE_ESTADISTICA") {
		t.Errorf("CBLESTAD writes = %v", c.Writes)
	}
	// Olas: los servicios compartidos primero, el núcleo después, el menú al final.
	if find(t, r, "PRSNTASA").Wave != 1 || find(t, r, "CBLLIQ01").Wave <= find(t, r, "PRCALINT").Wave || find(t, r, "PRMENU").Wave != len(r.Waves) {
		t.Errorf("olas: %+v", r.Waves)
	}
	if find(t, r, "PRVIEJO").Wave != 0 {
		t.Error("lo que se retira no va en ninguna ola")
	}
}

func TestSinJCLNoMarcaMuertos(t *testing.T) {
	r := radar.Analyze([]radar.File{{Name: "A.NSP", Data: []byte("DEFINE DATA LOCAL\n1 #X (N2)\nEND-DEFINE\nCALLNAT 'B' #X\nEND\n")},
		{Name: "B.NSN", Data: []byte("DEFINE DATA PARAMETER\n1 #X (N2)\nEND-DEFINE\nIF #X > 1\n  #X := 1\nEND-IF\nEND\n")}})
	a, b := find(t, r, "A"), find(t, r, "B")
	if a.Dead || !a.Entry || b.Dead || b.Kind != radar.KindSubprogram || a.Wave != 2 || b.Wave != 1 {
		t.Errorf("A=%+v B=%+v", a, b)
	}
}

func TestCicloDeLlamadas(t *testing.T) {
	src := func(call string) []byte {
		return []byte("DEFINE DATA PARAMETER\n1 #X (N2)\nEND-DEFINE\nCALLNAT '" + call + "' #X\nEND\n")
	}
	r := radar.Analyze([]radar.File{{Name: "MAIN.NSP", Data: []byte("CALLNAT 'X1' #A\nEND\n")},
		{Name: "X1.NSN", Data: src("X2")}, {Name: "X2.NSN", Data: src("X1")}})
	if find(t, r, "X1").Wave != find(t, r, "X2").Wave || find(t, r, "MAIN").Wave <= find(t, r, "X1").Wave {
		t.Errorf("olas %+v", r.Waves)
	}
}

func TestDetect(t *testing.T) {
	cases := map[string]string{
		"//JOB1 JOB (1),'X'\n//S1 EXEC PGM=A\n":                    radar.LangJCL,
		"       IDENTIFICATION DIVISION.\n       PROGRAM-ID. X.\n": radar.LangCOBOL,
		"       01 REG.\n          05 A PIC X(2).\n":               radar.LangCOBOL,
		"DEFINE DATA LOCAL\n1 #A (A1)\nEND-DEFINE\nEND\n":          radar.LangNatural,
		"hola mundo": "",
	}
	for src, want := range cases {
		if got := radar.Detect("sin-extension", []byte(src)); got != want {
			t.Errorf("Detect(%q) = %q, quiero %q", src, got, want)
		}
	}
}
