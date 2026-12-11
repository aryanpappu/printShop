package pwa

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// The logo (resources/js/components/Logo.tsx) drawn as shapes on a 32-unit
// grid, so the app icons are made from the same colours without shipping
// image files.
var (
	teal   = color.NRGBA{0x17, 0x59, 0x5d, 0xff}
	orange = color.NRGBA{0xf4, 0xa5, 0x2a, 0xff}
	white  = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	paper  = color.NRGBA{0xfb, 0xf8, 0xf1, 0xff}
)

type shape struct {
	// A rounded rectangle (x, y, w, h, r) or, with w = 0, a circle of
	// radius r centred on (x, y).
	x, y, w, h, r float64
	fill          color.NRGBA
}

var logo = []shape{
	{4, 11, 24, 12, 3, teal},
	{8, 3, 16, 11, 2.5, teal},
	{10, 5, 12, 7, 0.5, white},
	{8, 18, 16, 11, 2.5, teal},
	{10, 20, 12, 7, 0.5, orange},
	{24, 15.5, 0, 0, 1.3, orange},
}

// IconPNG draws the app icon at size × size pixels: the logo in the middle
// of a full-bleed light background, inside the safe zone of a maskable
// icon, so Android can crop it to any shape.
func IconPNG(size int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = paper.R, paper.G, paper.B, paper.A
	}

	// The logo spans 24 units across (4 to 28); scale it to 58% of the
	// icon, well inside the 80% safe zone, and centre it.
	scale := 0.58 * float64(size) / 24
	offX := float64(size)/2 - 16*scale
	offY := float64(size)/2 - 16*scale

	for py := range size {
		for px := range size {
			// The centre of the pixel, in logo units.
			ux := (float64(px) + 0.5 - offX) / scale
			uy := (float64(py) + 0.5 - offY) / scale
			for _, s := range logo {
				d := s.distance(ux, uy) * scale // in pixels
				cover := math.Max(0, math.Min(1, 0.5-d))
				if cover > 0 {
					blend(img, px, py, s.fill, cover)
				}
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)

	return buf.Bytes()
}

// distance is the signed distance from (x, y) to the shape's edge, negative
// inside.
func (s shape) distance(x, y float64) float64 {
	if s.w == 0 {
		return math.Hypot(x-s.x, y-s.y) - s.r
	}

	cx, cy := s.x+s.w/2, s.y+s.h/2
	qx := math.Abs(x-cx) - (s.w/2 - s.r)
	qy := math.Abs(y-cy) - (s.h/2 - s.r)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)

	return outside + inside - s.r
}

func blend(img *image.NRGBA, x, y int, c color.NRGBA, alpha float64) {
	i := img.PixOffset(x, y)
	for k, v := range []uint8{c.R, c.G, c.B} {
		img.Pix[i+k] = uint8(math.Round(float64(img.Pix[i+k])*(1-alpha) + float64(v)*alpha))
	}
}
