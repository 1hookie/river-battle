package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand"
)

var emblem = fyne.NewStaticResource("river.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><rect width="64" height="64" rx="14" fill="#163443"/><path fill="#5ce8c1" d="M29 9h6v7h10v10L32 21l-13 5V16h10zM8 35l22-9v21H17zm26-9 22 9-9 12H34zM9 51h46v4H9z"/></svg>`))

func rgb(c int) color.NRGBA { return color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255} }
func blend(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0., min(1., t))
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

// Пиксельный пейзаж. Рисуем один раз, с фиксированным расположением волн.
func landscape() image.Image {
	im := image.NewNRGBA(image.Rect(0, 0, 560, 144))
	rng := rand.New(rand.NewSource(42))
	rect := func(x, y, w, h, c int) {
		draw.Draw(im, image.Rect(x, y, x+w, y+h), image.NewUniform(rgb(c)), image.Point{}, draw.Src)
	}
	for y := 0; y < 144; y++ {
		for x := 0; x < 560; x++ {
			t := float64(y) / 92
			c := blend(rgb(0x244864), rgb(0xff9a73), t*t)
			if (x-425)*(x-425)+(y-64)*(y-64) < 36*36 {
				c = rgb(0xffe6a0)
			}
			if y >= 91 {
				c = blend(rgb(0x42778a), rgb(0x0b2338), float64(y-91)/52)
			}
			im.SetNRGBA(x, y, c)
		}
	}
	for range 45 {
		rect(230+rng.Intn(330), 12+rng.Intn(58), rng.Intn(32)+3, 1, 0xe29b88)
	}
	for layer, col := range []int{0x916177, 0x514967, 0x25394f} {
		for x := 0; x < 560; x++ {
			v := float64(x + layer*93)
			y := int(57 + float64(layer*10) + math.Sin(v*.035)*8 + math.Sin(v*.1)*3 + math.Sin(v*.33)*1.5 + math.Max(0, 26-math.Abs(float64(x-425))*.32))
			if y < 92 {
				rect(x, y, 1, 92-y, col)
			}
		}
	}
	for range 580 {
		x, y := rng.Intn(560), 92+rng.Intn(52)
		c := []int{0x24435b, 0x37657a, 0x192f46}[rng.Intn(3)]
		if abs := math.Abs(float64(x - 425)); abs < float64(rng.Intn(49)+5) {
			c = 0xffbb7d
		}
		rect(x, y, rng.Intn(14)+1, 1, c)
	}
	const ink = 0x0b192c
	// Корпус, палуба, рубка, мачты и антенны.
	for i := 0; i < 15; i++ {
		rect(281+i/2, 93+i, 207-i*2, 1, ink)
	}
	rect(288, 107, 177, 2, 0xd78b68)
	for _, r := range [][4]int{{302, 89, 145, 5}, {349, 80, 74, 10}, {358, 69, 13, 16}, {355, 68, 18, 3}, {378, 63, 28, 21}, {375, 62, 34, 6}, {381, 55, 18, 10}, {388, 29, 2, 34}, {377, 40, 25, 2}, {382, 34, 15, 2}, {379, 49, 21, 2}, {332, 53, 2, 38}, {326, 60, 14, 2}, {315, 83, 17, 7}, {437, 84, 17, 6}, {420, 80, 10, 10}, {293, 80, 1, 15}, {472, 82, 1, 14}} {
		rect(r[0], r[1], r[2], r[3], ink)
	}
	for i := 0; i < 40; i++ {
		rect(441+i, 85-i/5, 1, 2, ink)
		rect(321-i, 84-i/6, 1, 2, ink)
		rect(388-i, 38+i, 1, 1, ink)
		rect(390+i, 38+i, 1, 1, ink)
	}
	for i := 0; i < 6; i++ {
		rect(379+5*i, 64, 3, 2, 0xf6c48f)
	}
	for i := 0; i < 16; i++ {
		rect(301+9*i, 98, 2, 1, 0x488194)
	}
	rect(389, 30, 11, 4, 0xff7357)
	for range 85 {
		rect(280+rng.Intn(180), 109+rng.Intn(14), rng.Intn(23), 1, ink)
	}
	for x := 0; x < 310; x++ {
		for y := 0; y < 144; y++ {
			im.SetNRGBA(x, y, blend(rgb(0x102336), im.NRGBAAt(x, y), math.Pow(float64(x)/310, 3)))
		}
	}
	return im
}

var harbor = landscape()

func banner() *canvas.Image {
	img := canvas.NewImageFromImage(harbor)
	img.ScaleMode = canvas.ImageScalePixels
	img.SetMinSize(fyne.NewSize(760, 252))
	return img
}

var shipIcon = fyne.NewStaticResource("ship.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="#5ce8c1" d="M2 12h20l-4 6H6zM6 8h11v3H6zM10 4h4v4h-4z"/></svg>`))
var targetIcon = fyne.NewStaticResource("aim.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><g fill="none" stroke="#abd3e7" stroke-width="1.6"><circle cx="12" cy="12" r="7"/><path d="M12 1V8M12 16V23M1 12H8M16 12H23"/></g></svg>`))

func shipMark() *canvas.Image {
	m := canvas.NewImageFromResource(shipIcon)
	m.SetMinSize(fyne.NewSize(24, 24))
	return m
}
