package card

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// align is the text alignment relative to point x.
type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

// canvas is a drawing surface in base layout coordinates; scale converts them to pixels.
type canvas struct {
	img   *image.RGBA
	scale float64
	faces map[faceKey]font.Face
}

type faceKey struct {
	font *opentype.Font
	size float64
}

type point struct{ x, y float64 }

func newCanvas(width, height int, scale float64) *canvas {
	img := image.NewRGBA(image.Rect(0, 0, int(float64(width)*scale), int(float64(height)*scale)))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return &canvas{img: img, scale: scale, faces: map[faceKey]font.Face{}}
}

func (c *canvas) face(f *opentype.Font, size float64) (font.Face, error) {
	k := faceKey{f, size}
	if face, ok := c.faces[k]; ok {
		return face, nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size * c.scale, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, fmt.Errorf("create font face: %w", err)
	}
	c.faces[k] = face
	return face, nil
}

// measure returns the text width in layout coordinates.
func (c *canvas) measure(f *opentype.Font, size float64, text string) (float64, error) {
	face, err := c.face(f, size)
	if err != nil {
		return 0, err
	}
	return float64(font.MeasureString(face, text)) / 64 / c.scale, nil
}

// text draws a line of text with its baseline at y.
func (c *canvas) text(f *opentype.Font, size float64, col color.Color, x, y float64, a align, text string) error {
	face, err := c.face(f, size)
	if err != nil {
		return err
	}
	switch w := float64(font.MeasureString(face, text)) / 64 / c.scale; a {
	case alignCenter:
		x -= w / 2
	case alignRight:
		x -= w
	}
	d := font.Drawer{
		Dst:  c.img,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.Point26_6{X: fixed.Int26_6(x * c.scale * 64), Y: fixed.Int26_6(y * c.scale * 64)},
	}
	d.DrawString(text)
	return nil
}

// polygon fills an anti-aliased polygon.
func (c *canvas) polygon(col color.Color, pts ...point) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		minX, maxX = min(minX, p.x*c.scale), max(maxX, p.x*c.scale)
		minY, maxY = min(minY, p.y*c.scale), max(maxY, p.y*c.scale)
	}
	// Size the rasterizer to the shape, not the whole canvas.
	r := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX))+1, int(math.Ceil(maxY))+1)
	r = r.Intersect(c.img.Bounds())
	if r.Empty() {
		return
	}
	z := vector.NewRasterizer(r.Dx(), r.Dy())
	for i, p := range pts {
		x, y := float32(p.x*c.scale-float64(r.Min.X)), float32(p.y*c.scale-float64(r.Min.Y))
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(c.img, r, image.NewUniform(col), image.Point{})
}

// rect fills a rectangle.
func (c *canvas) rect(col color.Color, x1, y1, x2, y2 float64) {
	c.polygon(col, point{x1, y1}, point{x2, y1}, point{x2, y2}, point{x1, y2})
}

// line draws a segment of the given width.
func (c *canvas) line(col color.Color, width float64, a, b point) {
	dx, dy := b.x-a.x, b.y-a.y
	l := math.Hypot(dx, dy)
	if l == 0 {
		return
	}
	nx, ny := -dy/l*width/2, dx/l*width/2
	c.polygon(col,
		point{a.x + nx, a.y + ny}, point{b.x + nx, b.y + ny},
		point{b.x - nx, b.y - ny}, point{a.x - nx, a.y - ny})
}

// dashedVLine draws a vertical dashed line from y1 to y2.
func (c *canvas) dashedVLine(col color.Color, width, x, y1, y2, dash, gap float64) {
	for y := y1; y < y2; y += dash + gap {
		c.line(col, width, point{x, y}, point{x, min(y+dash, y2)})
	}
}

// triangle draws a right-pointing arrowhead whose left side is centered at (x, y).
func (c *canvas) triangle(col color.Color, x, y, size float64) {
	c.polygon(col, point{x, y - size/2}, point{x + size, y}, point{x, y + size/2})
}

// circle draws a filled circle of radius r centered at (x, y).
func (c *canvas) circle(col color.Color, x, y, r float64) {
	const n = 48
	pts := make([]point, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / n
		pts[i] = point{x + r*math.Cos(a), y + r*math.Sin(a)}
	}
	c.polygon(col, pts...)
}

// diamond draws a diamond centered at (x, y).
func (c *canvas) diamond(col color.Color, x, y, r float64) {
	c.polygon(col, point{x, y - r}, point{x + r, y}, point{x, y + r}, point{x - r, y})
}

func (c *canvas) png() ([]byte, error) {
	for _, f := range c.faces {
		_ = f.Close()
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, c.img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}
