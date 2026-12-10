package main

import (
	"math/rand"

	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
	"github.com/stefan-muehlebach/gg/fonts"
)

const (
	Width, Height = 512.0, 512.0
	OutFileName   = "text-transform.png"
)

type ConfigData struct {
	message    string
	color      colors.RGBA
	dist, size float64
}

var (
    BackColor = colors.RGBA{217, 206, 187, 255}
    LineColor = colors.RGBA{39, 39, 34, 255}
	TextFont   = fonts.LucidaSansDemibold
	ConfigList = []ConfigData{
		{"Go Programming", colors.Blue.Dark(0.5).Alpha(0.4), -280.0, 40.0},
		{"is much more", colors.Green.Dark(0.7).Alpha(0.5), -200.0, 28.0},
		{"than coding.", colors.Red.Dark(0.7).Alpha(0.6), -100.0, 25.0},
	}
)

func main() {
	gc := gg.NewContext(Width, Height)
	gc.SetFillColor(BackColor)
	gc.Clear()

	for _, conf := range ConfigList {
		face, _ := fonts.NewFace(TextFont, conf.size)
		gc.SetFontFace(face)
		gc.Identity()
		gc.Translate(Width/2, Height/2)
		gc.SetTextColor(conf.color)
		for i := 0; i < 50; i++ {
			angle := 0.5 + 0.2*rand.NormFloat64()
			scale := 0.97 + 0.08*rand.NormFloat64()
			gc.Rotate(angle)
			gc.Scale(scale, scale)
			gc.DrawStringAnchored(conf.message, 0.0, conf.dist, 0.5, 0.5)
		}
	}
	gc.SavePNG(OutFileName)
}
