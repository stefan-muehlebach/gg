package colors

import (
    "image/color"
)

type TinyAlpha struct {
	HB, LB uint8
}

func NewTinyAlpha(r, g, b, a uint8) TinyAlpha {
	hb := (r & 0xF8) | ((g & 0xFC) >> 5)
	lb := ((g & 0xFC) << 3) | ((b & 0xF8) >> 3)
	return TinyAlpha{hb, lb}
}

func NewTinyHexAlpha(hex uint32) TinyAlpha {
	r := uint8((hex >> 24) & 0xff)
	g := uint8((hex >> 16) & 0xff)
	b := uint8((hex >> 8) & 0xff)
    a := uint8((hex >> 0) & 0xff)
	return NewTinyAlpha(r, g, b, a)
}

func (c TinyAlpha) BitsPerPixel() int {
	return 24
}

func (c TinyAlpha) BytesPerPixel() int {
    return 2
}

func (c TinyAlpha) RGBA() (r, g, b, a uint32) {
    a = uint32(c.HB & 0xF0)
    a |= a << 8
	r = uint32(c.HB & 0x0F)
	r |= r << 8
	g = uint32(c.LB & 0xF0)
	g |= g << 8
	b = uint32(c.LB & 0x0F)
	b |= b << 8
	return
}


//----------------------------------------------------------------------------

type TinyColor struct {
	HB, LB uint8
}

func NewTinyColor(r, g, b uint8) TinyColor {
	hb := (r & 0xF8) | ((g & 0xFC) >> 5)
	lb := ((g & 0xFC) << 3) | ((b & 0xF8) >> 3)
	return TinyColor{hb, lb}
}

func NewTinyHexColor(hex uint32) TinyColor {
	r := uint8((hex >> 16) & 0xff)
	g := uint8((hex >> 8) & 0xff)
	b := uint8((hex >> 0) & 0xff)
	return NewTinyColor(r, g, b)
}

func (c TinyColor) BitsPerPixel() int {
	return 24
}

func (c TinyColor) BytesPerPixel() int {
    return 2
}

func (c TinyColor) RGBA() (r, g, b, a uint32) {
	r = uint32(c.HB & 0xF8)
	r |= r << 8
	g = uint32(((c.HB & 0x07) << 5) | ((c.LB & 0xE0) >> 3))
	g |= g << 8
	b = uint32((c.LB << 3) & 0xF8)
	b |= b << 8
	a = 0xffff
	return
}

var (
	TinyModel color.Model = color.ModelFunc(tinyModel)
    TinyAlphaModel color.Model = color.ModelFunc(tinyAlpha)
)

func tinyModel(c color.Color) color.Color {
	if _, ok := c.(TinyColor); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	if a == 0xffff {
		r = (r >> 8)
		g = (g >> 8)
		b = (b >> 8)
	} else if a == 0x0000 {
        r, g, b = 0x00, 0x00, 0x00
	} else {
        	r = (r * 0xffff) / a
        	r = (r >> 8)
        	g = (g * 0xffff) / a
        	g = (g >> 8)
        	b = (b * 0xffff) / a
        	b = (b >> 8)
    }
	return NewTinyColor(uint8(r), uint8(g), uint8(b))
}

func tinyAlpha(c color.Color) color.Color {
	if _, ok := c.(TinyAlpha); ok {
		return c
	}
	r, g, b, a := c.RGBA()
	if a == 0xffff {
		r = (r >> 8)
		g = (g >> 8)
		b = (b >> 8)
	} else if a == 0x0000 {
        r, g, b = 0x00, 0x00, 0x00
	} else {
        	r = (r * 0xffff) / a
        	r = (r >> 8)
        	g = (g * 0xffff) / a
        	g = (g >> 8)
        	b = (b * 0xffff) / a
        	b = (b >> 8)
    }
	return NewTinyAlpha(uint8(r), uint8(g), uint8(b), uint8(a))
}

