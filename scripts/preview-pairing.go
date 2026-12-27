//go:build ignore

// Render the full HeyPlay panel with an extra Bluetooth pairing sheet.
// This offline preview never submits to the gateway or contacts BlueZ.
package main

import (
	"bytes"
	"html/template"
	"os"
	"strings"
)

func read(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// Fail on a panel layout change instead of shipping a partial preview.
func replace(s, marker, value string) string {
	if strings.Count(s, marker) != 1 {
		panic("unexpected panel structure: " + marker)
	}
	return strings.Replace(s, marker, value, 1)
}

func main() {
	// Run the production templates and its form, picker and guide JS. The
	// offline controller replaces network polling and handles form submits.
	panel, _, ok := strings.Cut(read("lab/miair/panel.html"), "  window.addEventListener('pageshow'")
	if !ok {
		panic("missing polling boundary")
	}
	panel = replace(panel, "<title>HeyPlay</title>", `<title>HeyPlay · 完整面板预览</title>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-preview'; base-uri 'none'; form-action 'none'">`)
	panel = replace(panel, "</head>", `{{template "bt-style"}}</head>`)
	panel = replace(panel, "</main>", `</main>{{template "bt-dialogs"}}`)
	panel = replace(panel, `{{if .MiPlay}}checked{{end}}>
        </label>`, `{{if .MiPlay}}checked{{end}}>
        </label>
        {{template "bt-row"}}`)
	panel = replace(panel, "HeyPlay 0.4.1", "HeyPlay · 离线预览")
	panel = replace(panel, "const settings=$('#settings')", "let settings=$('#settings')")
	panel = replace(panel, `href="/app/heyplay"`, `href="#"`)
	panel = strings.ReplaceAll(panel, `action="/app/heyplay/control"`, `action="#"`)
	panel += `{{template "local-form"}}
})();
</script>
{{template "bt-demo"}}
</body></html>`
	t := template.Must(template.New("panel").Parse(panel))
	template.Must(t.Parse(read("lab/bluetooth/pairing.html")))
	type choice struct {
		ID, Name string
		Selected bool
	}
	outputs := []choice{
		{"usb", "USB · Audioengine A+ (hw:2,0)", true},
		{"analog", "内置声卡 · 3.5 mm 模拟输出 (hw:0,0)", false},
		{"dac", "USB · FiiO K3 (hw:3,0)", false},
	}
	inputs := []choice{
		{"eth0", "eth0 · 192.0.2.24", true},
		{"eth1", "eth1 · 198.51.100.42", false},
	}
	model := map[string]any{
		"Running": true, "Auto": true, "AirPlay": true, "DLNA": true, "MiPlay": true,
		"Nonce": "preview", "CSRF": "", "Revision": "", "Notice": "", "Problem": "",
		"Inputs": inputs, "Outputs": outputs, "DeviceName": outputs[0].Name, "HostName": inputs[0].Name,
	}
	var out bytes.Buffer
	if err := t.Execute(&out, model); err != nil {
		panic(err)
	}
	for _, forbidden := range []string{"/app/heyplay", "fetch(", "ZgotmplZ", "<no value>"} {
		if strings.Contains(out.String(), forbidden) {
			panic("invalid offline preview: " + forbidden)
		}
	}
	out.WriteString("\n<!--\n" + read("packaging/receiver/LICENSE.ios27") + "\n-->\n")
	if _, err := out.WriteTo(os.Stdout); err != nil {
		panic(err)
	}
}
