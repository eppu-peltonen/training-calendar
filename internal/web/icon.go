package web

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// The icon's colours: the light theme's primary colour role, and white.
var (
	iconBackground = color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff}
	iconBars       = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// iconBarRects are the bars of the Material Symbols "bar_chart" icon, which the navigation
// bar's Year destination shows, as x0, y0, x1, y1 on its 24-unit grid.
var iconBarRects = [][4]float64{
	{5, 9.2, 8, 19},
	{10.6, 5, 13.4, 19},
	{16.2, 13, 19, 19},
}

// iconScale is the share of the icon's width the bars span. The bars stay inside the middle
// circle that a maskable icon's safe zone keeps, so a phone may crop the icon to any shape.
const iconScale = 0.5

// appIcon draws the app's icon, size pixels square, as a PNG: white bars on the primary colour.
func appIcon(size int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	unit := iconScale * float64(size) / 14 // the bars span 14 of the grid's 24 units
	for py := range size {
		for px := range size {
			// The pixel's centre on the grid, whose middle, 12, is the icon's.
			x := (float64(px)+0.5-float64(size)/2)/unit + 12
			y := (float64(py)+0.5-float64(size)/2)/unit + 12
			img.Set(px, py, iconBackground)
			for _, b := range iconBarRects {
				if x >= b[0] && x < b[2] && y >= b[1] && y < b[3] {
					img.Set(px, py, iconBars)
				}
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		panic(err) // encoding an image in memory does not fail
	}
	return out.Bytes()
}
