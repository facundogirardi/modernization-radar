// Comando radar: analiza un directorio de fuentes desde la línea de comandos.
//
//	radar [-json] <directorio>
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/facundogirardi/modernization-radar/internal/radar"
	"github.com/facundogirardi/modernization-radar/internal/samples"
)

func main() {
	asJSON := flag.Bool("json", false, "salida JSON completa")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: radar [-json] <directorio>   (sin directorio usa el ejemplo incluido)")
		flag.PrintDefaults()
	}
	flag.Parse()
	var files []radar.File
	if dir := flag.Arg(0); dir != "" {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(dir, p)
			files = append(files, radar.File{Name: filepath.ToSlash(rel), Data: b})
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		files = samples.Banco()
	}
	r := radar.Analyze(files)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return
	}
	fmt.Printf("%-10s %-8s %-12s %4s %4s %4s %4s %4s  %-12s %s\n", "NOMBRE", "LENG", "TIPO", "LOC", "CC", "CPLX", "ACOP", "OLA", "CUADRANTE", "ESF")
	for _, c := range r.Components {
		fmt.Printf("%-10s %-8s %-12s %4d %4d %4d %4d %4d  %-12s %s\n", c.Name, c.Lang, c.Kind, c.LOC, c.Cyclomatic, c.Complexity, c.Coupling, c.Wave, c.Quadrant, c.Effort)
	}
	fmt.Println()
	for _, w := range r.Waves {
		fmt.Printf("Ola %d: %s | jobs: %s | datos: %s\n", w.N, strings.Join(w.Components, ", "), strings.Join(w.Jobs, ", "), strings.Join(w.Data, ", "))
	}
	fmt.Printf("\n%+v\n", r.Summary)
	for _, w := range r.Warnings {
		fmt.Println("aviso:", w)
	}
}
