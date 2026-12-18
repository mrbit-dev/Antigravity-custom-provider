package studioassets

import (
	"bytes"
	"embed"
)

//go:embed index.html app.css app.js
var FS embed.FS

func IndexHTML() ([]byte, error) {
	return FS.ReadFile("index.html")
}

func AppCSS() ([]byte, error) {
	return FS.ReadFile("app.css")
}

func AppJS() ([]byte, error) {
	return FS.ReadFile("app.js")
}

// BuildSidecarHTML renders a self-contained single-file HTML document for
// Antigravity's sidecar host (with /preload.js and inlined CSS/JS).
func BuildSidecarHTML() ([]byte, error) {
	htmlBytes, err := IndexHTML()
	if err != nil {
		return nil, err
	}
	cssBytes, err := AppCSS()
	if err != nil {
		return nil, err
	}
	jsBytes, err := AppJS()
	if err != nil {
		return nil, err
	}

	out := bytes.Replace(htmlBytes, []byte("<!-- LUNA_PRELOAD -->"), []byte(`<script src="/preload.js"></script>`), 1)
	out = bytes.Replace(
		out,
		[]byte(`<link rel="stylesheet" href="/studio/assets/app.css">`),
		append(append([]byte("<style>\n"), cssBytes...), []byte("\n</style>")...),
		1,
	)
	out = bytes.Replace(
		out,
		[]byte(`<script src="/studio/assets/app.js"></script>`),
		append(append([]byte("<script>\n"), jsBytes...), []byte("\n</script>")...),
		1,
	)
	return out, nil
}
