package card

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strconv"
)

// painter is the set of shapes the avatar and the calendar are drawn with,
// so they can be rendered both to PNG (canvas) and to SVG (svgCanvas).
type painter interface {
	polygon(col color.Color, pts ...point)
	rect(col color.Color, x1, y1, x2, y2 float64)
	line(col color.Color, width float64, a, b point)
	circle(col color.Color, x, y, r float64)
}

// svgCanvas collects shapes as SVG elements.
type svgCanvas struct {
	width, height int
	buf           bytes.Buffer
}

func newSVGCanvas(width, height int) *svgCanvas {
	return &svgCanvas{width: width, height: height}
}

func (s *svgCanvas) polygon(col color.Color, pts ...point) {
	s.buf.WriteString(`<path d="`)
	for i, p := range pts {
		if i == 0 {
			s.buf.WriteByte('M')
		} else {
			s.buf.WriteByte('L')
		}
		fmt.Fprintf(&s.buf, "%s %s", num(p.x), num(p.y))
	}
	fmt.Fprintf(&s.buf, `Z"%s/>`+"\n", fill(col))
}

func (s *svgCanvas) rect(col color.Color, x1, y1, x2, y2 float64) {
	fmt.Fprintf(&s.buf, `<rect x="%s" y="%s" width="%s" height="%s"%s/>`+"\n",
		num(x1), num(y1), num(x2-x1), num(y2-y1), fill(col))
}

func (s *svgCanvas) line(col color.Color, width float64, a, b point) {
	c, op := hexColor(col)
	fmt.Fprintf(&s.buf, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="%s"%s/>`+"\n",
		num(a.x), num(a.y), num(b.x), num(b.y), c, num(width), opacity("stroke-opacity", op))
}

func (s *svgCanvas) circle(col color.Color, x, y, r float64) {
	fmt.Fprintf(&s.buf, `<circle cx="%s" cy="%s" r="%s"%s/>`+"\n", num(x), num(y), num(r), fill(col))
}

func (s *svgCanvas) bytes() []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		s.width, s.height, s.width, s.height)
	out.Write(s.buf.Bytes())
	out.WriteString("</svg>\n")
	return out.Bytes()
}

// num formats a coordinate with at most two decimals, to keep the file small.
func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

func fill(col color.Color) string {
	c, op := hexColor(col)
	return fmt.Sprintf(` fill="%s"%s`, c, opacity("fill-opacity", op))
}

func opacity(attr string, op float64) string {
	if op >= 1 {
		return ""
	}
	return fmt.Sprintf(` %s="%s"`, attr, num(op))
}

// hexColor returns the color as #rrggbb and its opacity.
func hexColor(col color.Color) (string, float64) {
	n := color.NRGBAModel.Convert(col).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", n.R, n.G, n.B), float64(n.A) / 255
}
