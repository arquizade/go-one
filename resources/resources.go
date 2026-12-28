package resources

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed views
var files embed.FS

//nolint:gochecknoglobals // Embedded templates, read by bootstrap.Options.
var Views = viewsFS()

func viewsFS() fs.FS {
	sub, err := fs.Sub(files, "views")
	if err != nil {
		panic(fmt.Sprintf("resources: open embedded views: %v", err))
	}

	return sub
}
