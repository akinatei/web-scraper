package templates

import (
	"path/filepath"

	"github.com/gin-contrib/multitemplate"
)

func LoadTemplates() multitemplate.Renderer {
	r := multitemplate.NewRenderer()

	layout := "internal/templates/layout.html"

	pages, err := filepath.Glob("internal/templates/*.html")
	if err != nil {
		panic(err)
	}

	for _, page := range pages {
		base := filepath.Base(page)
		if base == "layout.html" {
			continue
		}
		r.AddFromFiles(base, page, layout)
	}

	return r
}
