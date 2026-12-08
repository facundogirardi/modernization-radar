// Package samples embebe un portfolio de ejemplo: un sistema ficticio de préstamos y cuentas
// de un banco inventado, escrito para mostrar los distintos casos del radar.
package samples

import (
	"embed"
	"io/fs"
	"sort"

	"github.com/facundogirardi/modernization-radar/internal/radar"
)

//go:embed banco
var files embed.FS

// Banco devuelve los fuentes del ejemplo ordenados por nombre.
func Banco() []radar.File {
	var out []radar.File
	_ = fs.WalkDir(files, "banco", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := files.ReadFile(p)
		if err != nil {
			return err
		}
		out = append(out, radar.File{Name: d.Name(), Data: b})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
