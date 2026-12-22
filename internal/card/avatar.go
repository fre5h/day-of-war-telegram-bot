package card

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// Colors of the Ukrainian and Russian flags, and of the calendar.
var (
	uaBlue    = color.RGBA{0x00, 0x57, 0xb7, 0xff}
	uaYellow  = color.RGBA{0xff, 0xd7, 0x00, 0xff}
	ruRed     = color.RGBA{0xd5, 0x2b, 0x1e, 0xff}
	blood     = color.RGBA{0x8e, 0x05, 0x0c, 0xff}
	emptyCell = color.RGBA{0xec, 0xec, 0xec, 0xff}
	ringGrey  = color.RGBA{0x3a, 0x3a, 0x3a, 0xff}
	shadow    = color.NRGBA{0x00, 0x00, 0x00, 0x40}
)

// The bot avatar is 640×640. Telegram crops avatars to a circle, so the calendar is centered.
const avatarSize = 640

// Calendar grid: a 7×5 month with a few empty cells at both ends.
const (
	calCols, calRows = 7, 5
	calLeading       = 2 // empty cells of the previous month
	calTrailing      = 4 // days that haven't come yet
)

// RenderAvatarPNG draws the bot avatar: a calendar with its days painted in blood
// on top of the Ukrainian flag.
func RenderAvatarPNG() ([]byte, error) {
	c := newCanvas(avatarSize, avatarSize, 1)
	drawAvatar(c)
	return c.png()
}

// RenderAvatarSVG draws the same avatar as RenderAvatarPNG, as an SVG image.
func RenderAvatarSVG() []byte {
	s := newSVGCanvas(avatarSize, avatarSize)
	drawAvatar(s)
	return s.bytes()
}

func drawAvatar(p painter) {
	p.rect(uaBlue, 0, 0, avatarSize, avatarSize/2)
	p.rect(uaYellow, 0, avatarSize/2, avatarSize, avatarSize)
	drawCalendar(p, 130, 125, 510, 525)
}

// drawCalendar draws a wall calendar with its days painted in blood
// into the box (x1, y1)–(x2, y2). All sizes scale with the box width.
func drawCalendar(c painter, x1, y1, x2, y2 float64) {
	// Fixed seed, so the image is the same on every run.
	rnd := rand.New(rand.NewPCG(2014, 2022))
	k := (x2 - x1) / 380 // the proportions below are for a 380 px wide calendar

	header := (y2 - y1) * 0.195
	radius, pad, gap := 22*k, 22*k, 8*k

	// Shadow, sheet and header.
	c.polygon(shadow, roundedRect(x1+8*k, y1+12*k, x2+8*k, y2+12*k, radius)...)
	c.polygon(color.White, roundedRect(x1, y1, x2, y2, radius)...)
	c.polygon(ruRed, roundedRect(x1, y1, x2, y1+header+radius, radius)...)
	c.rect(color.White, x1, y1+header, x2, y1+header+radius)

	// Rings the calendar hangs on.
	for _, x := range []float64{x1 + 95*k, (x1 + x2) / 2, x2 - 95*k} {
		c.circle(color.RGBA{0x9e, 0x1a, 0x12, 0xff}, x, y1+28*k, 11*k)
		c.polygon(ringGrey, roundedRect(x-7*k, y1-26*k, x+7*k, y1+32*k, 7*k)...)
	}

	// Grid of days.
	gridTop := y1 + header + pad
	cellW := (x2 - x1 - 2*pad - (calCols-1)*gap) / calCols
	cellH := (y2 - gridTop - pad - (calRows-1)*gap) / calRows

	type cell struct{ x, y float64 }
	var bloody []cell
	for i := range calCols * calRows {
		x := x1 + pad + float64(i%calCols)*(cellW+gap)
		y := gridTop + float64(i/calCols)*(cellH+gap)
		if i < calLeading || i >= calCols*calRows-calTrailing {
			c.polygon(emptyCell, roundedRect(x, y, x+cellW, y+cellH, 5*k)...)
			continue
		}
		c.polygon(blood, smear(rnd, x, y, x+cellW, y+cellH, 2.5*k)...)
		bloody = append(bloody, cell{x, y})
	}

	// Blood drips from some of the days.
	for _, b := range bloody {
		if rnd.Float64() > 0.45 {
			continue
		}
		w := (5 + rnd.Float64()*4) * k
		x := b.x + w + rnd.Float64()*(cellW-2*w)
		top := b.y + cellH - 4*k
		bottom := min(top+(10+rnd.Float64()*26)*k, y2-10*k)
		c.line(blood, w, point{x, top}, point{x, bottom})
		c.circle(blood, x, bottom, w*0.8)
	}
}

// roundedRect returns the outline of a rectangle with rounded corners.
func roundedRect(x1, y1, x2, y2, r float64) []point {
	const steps = 8
	corners := []struct{ cx, cy, from float64 }{
		{x2 - r, y1 + r, -math.Pi / 2},
		{x2 - r, y2 - r, 0},
		{x1 + r, y2 - r, math.Pi / 2},
		{x1 + r, y1 + r, math.Pi},
	}
	pts := make([]point, 0, 4*(steps+1))
	for _, k := range corners {
		for i := range steps + 1 {
			a := k.from + math.Pi/2*float64(i)/steps
			pts = append(pts, point{k.cx + r*math.Cos(a), k.cy + r*math.Sin(a)})
		}
	}
	return pts
}

// smear returns the outline of a cell with rough edges, as if painted with a brush;
// amp is how far the edges wander.
func smear(rnd *rand.Rand, x1, y1, x2, y2, amp float64) []point {
	step := max(amp*2.4, 2)
	jitter := func() float64 { return (rnd.Float64() - 0.5) * amp }
	var pts []point
	for x := x1; x < x2; x += step {
		pts = append(pts, point{x, y1 + jitter()})
	}
	for y := y1; y < y2; y += step {
		pts = append(pts, point{x2 + jitter(), y})
	}
	for x := x2; x > x1; x -= step {
		pts = append(pts, point{x, y2 + jitter()})
	}
	for y := y2; y > y1; y -= step {
		pts = append(pts, point{x1 + jitter(), y})
	}
	return pts
}
