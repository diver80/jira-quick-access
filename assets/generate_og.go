//go:build ignore

// generate_og composes docs/og.png, the 1200×630 Open Graph / social preview image of the project
// site, from assets/icon.png and the screenshots docs/screenshots/rest.png and fan.png, with the
// Inter font that gogpu/ui ships. Run it from the repository root:
//
//	go run assets/generate_og.go "$(go list -m -f '{{.Dir}}' github.com/gogpu/ui)/internal/render/fonts"
//
// When the screenshots are replaced, check the crop rectangles below (fanSrc, rSrc).
package main

import (
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const W, H = 1200, 630

func load(p string) image.Image {
	f, err := os.Open(p)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	m, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}
	return m
}

func face(p string, size float64) font.Face {
	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	f, err := opentype.Parse(b)
	if err != nil {
		panic(err)
	}
	fc, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err)
	}
	return fc
}

func text(dst draw.Image, fc font.Face, x, y int, s string, c color.Color) int {
	d := &font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: fc, Dot: fixed.P(x, y)}
	d.DrawString(s)
	return d.Dot.X.Round()
}

func width(fc font.Face, s string) int { return font.MeasureString(fc, s).Round() }

// roundMask returns an alpha mask of a rounded rectangle (anti-aliased).
func roundMask(w, h int, r float64) *image.Alpha {
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			cx := math.Max(r, math.Min(float64(w)-r, px))
			cy := math.Max(r, math.Min(float64(h)-r, py))
			d := math.Hypot(px-cx, py-cy) - r
			a := math.Max(0, math.Min(1, .5-d))
			m.SetAlpha(x, y, color.Alpha{uint8(a * 255)})
		}
	}
	return m
}

// shadow darkens a blurred rounded rect under a card.
func shadow(dst *image.RGBA, rect image.Rectangle, r, blur, strength float64) {
	for y := rect.Min.Y - int(blur*2); y < rect.Max.Y+int(blur*2); y++ {
		for x := rect.Min.X - int(blur*2); x < rect.Max.X+int(blur*2); x++ {
			if !(image.Point{x, y}.In(dst.Bounds())) {
				continue
			}
			px, py := float64(x)+.5, float64(y)+.5
			cx := math.Max(float64(rect.Min.X)+r, math.Min(float64(rect.Max.X)-r, px))
			cy := math.Max(float64(rect.Min.Y)+r, math.Min(float64(rect.Max.Y)-r, py))
			d := math.Hypot(px-cx, py-cy) - r
			a := strength * (1 - smooth(-blur, blur, d))
			c := dst.RGBAAt(x, y)
			k := 1 - a
			dst.SetRGBA(x, y, color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), 255})
		}
	}
}

func smooth(e0, e1, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-e0)/(e1-e0)))
	return t * t * (3 - 2*t)
}

func main() {
	if len(os.Args) != 2 {
		println("usage: go run assets/generate_og.go <dir with Inter-Bold.ttf and Inter-Regular.ttf>")
		os.Exit(2)
	}
	repo, out, inter := ".", "docs/og.png", os.Args[1]
	dst := image.NewRGBA(image.Rect(0, 0, W, H))

	// Background: dark blue diagonal gradient with two soft glows (as on the site).
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			t := (float64(x)/W + float64(y)/H) / 2
			r := 16 + (27-16)*t
			g := 19 + (33-19)*t
			b := 31 + (64-31)*t
			g1 := math.Exp(-(math.Pow((float64(x)-150)/520, 2)+math.Pow((float64(y)-60)/330, 2))*2.2) * .32
			r, g, b = r+(122-r)*g1, g+(162-g)*g1, b+(247-b)*g1
			g2 := math.Exp(-(math.Pow((float64(x)-1150)/480, 2)+math.Pow((float64(y)-640)/420, 2))*2.2) * .22
			r, g, b = r+(187-r)*g2, g+(154-g)*g2, b+(247-b)*g2
			dst.SetRGBA(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	bg := image.NewRGBA(dst.Bounds())
	draw.Draw(bg, bg.Bounds(), dst, image.Point{}, draw.Src)

	// Fan: the ticket column of fan.png (x 249..490, from below the header), scaled 1.0, at the right edge.
	fan := load(filepath.Join(repo, "docs/screenshots/fan.png"))
	fanSrc := image.Rect(249, 296, 490, 296+700)
	fx, fy := W-28-fanSrc.Dx(), -10
	fanRect := image.Rect(fx, fy, fx+fanSrc.Dx(), fy+fanSrc.Dy())
	shadow(dst, fanRect, 26, 40, .4)
	draw.Draw(dst, fanRect, fan, fanSrc.Min, draw.Over)

	// Rest capsule: rest.png (x 81..152, y 37..483) masked to its rounded shape, scaled 1.0.
	rest := load(filepath.Join(repo, "docs/screenshots/rest.png"))
	rSrc := image.Rect(81, 37, 152, 483)
	rx, ry := fx-60-rSrc.Dx(), 96
	rRect := image.Rect(rx, ry, rx+rSrc.Dx(), ry+rSrc.Dy())
	shadow(dst, rRect, 35, 26, .5)
	draw.DrawMask(dst, rRect, rest, rSrc.Min, roundMask(rSrc.Dx(), rSrc.Dy(), 35.5), image.Point{}, draw.Over)

	// Fade the fan out at the bottom into the background.
	for y := H - 150; y < H; y++ {
		a := smooth(float64(H-150), float64(H), float64(y)) * .92
		for x := fx - 40; x < W; x++ {
			c := dst.RGBAAt(x, y)
			b := bg.RGBAAt(x, y)
			br, bgc, bb := float64(b.R), float64(b.G), float64(b.B)
			dst.SetRGBA(x, y, color.RGBA{uint8(float64(c.R)*(1-a) + br*a), uint8(float64(c.G)*(1-a) + bgc*a), uint8(float64(c.B)*(1-a) + bb*a), 255})
		}
	}
	// Accent line on the screen edge.
	for y := 0; y < H; y++ {
		t := float64(y) / H
		c := color.RGBA{uint8(122 + (187-122)*t), uint8(162 + (154-162)*t), 247, 255}
		for x := W - 6; x < W; x++ {
			dst.SetRGBA(x, y, c)
		}
	}

	// Icon + name.
	icon := load(filepath.Join(repo, "assets/icon.png"))
	iconSmall := image.NewRGBA(image.Rect(0, 0, 96, 96))
	xdraw.CatmullRom.Scale(iconSmall, iconSmall.Bounds(), icon, icon.Bounds(), draw.Over, nil)
	draw.Draw(dst, image.Rect(66, 80, 162, 176), iconSmall, image.Point{}, draw.Over)
	bold := filepath.Join(inter, "Inter-Bold.ttf")
	reg := filepath.Join(inter, "Inter-Regular.ttf")
	white := color.RGBA{232, 234, 243, 255}
	text(dst, face(bold, 40), 178, 141, "Jira Quick Access", white)

	// Headline.
	h := face(bold, 62)
	accent := color.RGBA{122, 162, 247, 255}
	text(dst, h, 72, 262, "Your Jira tickets,", white)
	x := text(dst, h, 72, 332, "at the ", white)
	x = text(dst, h, x, 332, "edge", accent)
	text(dst, h, x, 332, " of your", white)
	text(dst, h, 72, 402, "screen.", white)

	// Sub line.
	sub := face(reg, 25)
	grey := color.RGBA{185, 189, 208, 255}
	text(dst, sub, 72, 458, "A native macOS app: a capsule on the screen edge,", grey)
	text(dst, sub, 72, 492, "a fan of tickets, one click to open.", grey)

	// Chips.
	cf := face(bold, 18)
	cx := 72
	for _, s := range []string{"Jira Cloud + Data Center", "macOS", "Free · MIT"} {
		w := width(cf, s) + 30
		chip := image.Rect(cx, 530, cx+w, 566)
		m := roundMask(chip.Dx(), chip.Dy(), 18)
		draw.DrawMask(dst, chip, image.NewUniform(color.RGBA{255, 255, 255, 46}), image.Point{}, m, image.Point{}, draw.Over)
		inner := roundMask(chip.Dx()-2, chip.Dy()-2, 17)
		draw.DrawMask(dst, chip.Inset(1), image.NewUniform(color.RGBA{24, 29, 48, 235}), image.Point{}, inner, image.Point{}, draw.Over)
		text(dst, cf, cx+15, 554, s, color.RGBA{201, 206, 227, 255})
		cx += w + 10
	}

	f, err := os.Create(out)
	if err != nil {
		panic(err)
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, dst); err != nil {
		panic(err)
	}
	f.Close()
}
