//go:build tinygo

// Code generated  DO NOT EDIT.

package fonts

// WICHTIG: Diese Datei sollte nicht manuell angepasst werden!
// Sie wird automatisch per Script neu erzeugt. Allfaellige manuelle
// Anpassungen werden damit ueberschrieben.

import (
	"embed"
	// "golang.org/x/image/font/gofont/goitalic"
	// "golang.org/x/image/font/gofont/goregular"
	// "golang.org/x/image/font/gofont/gomedium"
)

//go:embed FontFiles/*.ttf FontFiles/*.otf
var fontFiles embed.FS

var (
	// GoRegular     = NewFont(0, goregular.TTF)
	// GoItalic      = NewFont(0, goitalic.TTF)
	// GoMedium                            = NewFont(0, gomedium.TTF)
	seafordTTF, _ = fontFiles.ReadFile(`FontFiles/030-Seaford.ttf`)
	Seaford       = NewFont(30, seafordTTF)
)

var Map = map[string]*Font{
	// "GoRegular": GoRegular,
	// "GoItalic":  GoItalic,
	// "GoMedium": GoMedium,
	"Seaford": Seaford,
}

var Names = []string{
	// "GoRegular",
	// "GoItalic",
	// "GoMedium",
	"Seaford",
}
