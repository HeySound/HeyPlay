//go:build ignore

// Render a standalone, offline Bluetooth interaction demo from local assets.
// Run at the repository root. No runtime connection to the panel or BlueZ.
package main

import (
	"os"
	"strings"
	"text/template"
)

func read(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func main() {
	panel := read("lab/miair/panel.html")
	_, styles, ok := strings.Cut(panel, "<style>")
	css, _, end := strings.Cut(styles, "</style>")
	if !ok || !end {
		panic("missing panel stylesheet")
	}
	t := template.Must(template.New("panel").Parse(panel))
	template.Must(t.New("pair").Parse(read("lab/bluetooth/pairing.html")))
	if err := t.ExecuteTemplate(os.Stdout, "pair", css); err != nil {
		panic(err)
	}
	license := "\n<!--\n" + read("packaging/receiver/LICENSE.ios27") + "\n-->\n"
	if _, err := os.Stdout.WriteString(license); err != nil {
		panic(err)
	}
}
