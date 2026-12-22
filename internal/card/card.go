// Package card renders the images the bot replies with.
package card

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

// Liberation Sans is metric-compatible with Arial/Helvetica and covers Cyrillic.
// Licensed under SIL OFL 1.1, see fonts/LICENSE-LiberationFonts.
var (
	//go:embed fonts/LiberationSans-Regular.ttf
	regularTTF []byte
	//go:embed fonts/LiberationSans-Bold.ttf
	boldTTF []byte
	//go:embed fonts/LiberationSans-Italic.ttf
	italicTTF []byte
)

var (
	regularFont = mustParse(regularTTF)
	boldFont    = mustParse(boldTTF)
	italicFont  = mustParse(italicTTF)

	black    = color.RGBA{0x00, 0x00, 0x00, 0xff}
	linkGrey = color.RGBA{0x99, 0x99, 0x99, 0xff}
	red      = color.RGBA{0xe3, 0x1e, 0x24, 0xff}
)

// Scale is how many times the image is larger than the 880×500 base layout,
// so the text stays sharp after Telegram compresses it.
const Scale = 2

// Base layout (in pixels at Scale = 1).
const (
	baseWidth  = 880
	baseHeight = 500
	margin     = 24
	linkSize   = 18
	dayGap     = 28 // gap between "600-й" and "день"
)

// BotLink is shown in the top right corner of every image the bot sends.
const BotLink = "https://t.me/DayOfWarBot"

// Card holds the data for the /day image.
type Card struct {
	Lang             *Lang
	Date             time.Time // date shown at the top
	InvasionDay      int       // day number since the full-scale invasion began
	InvasionDuration string    // e.g. "4 роки, 9 місяців, 27 днів", in Lang
	WarDay           int       // day number since the war began
	WarDuration      string
	InvasionStart    time.Time
	WarStart         time.Time
}

type line struct {
	font     *opentype.Font
	size     float64
	color    color.Color
	x        float64 // offset from the left margin
	baseline float64
	text     string
}

// RenderPNG draws the /day image and returns it as PNG.
func RenderPNG(c Card) ([]byte, error) {
	dayNumber := c.Lang.DayNumber(c.InvasionDay)
	const bigSize = 180

	const daySize = 92
	bigWidth, err := measure(boldFont, bigSize, dayNumber)
	if err != nil {
		return nil, err
	}
	lines := []line{
		{regularFont, 30, black, 0, 48, c.Date.Format("02.01.2006")},
		{boldFont, bigSize, black, 0, 221, dayNumber},
		{boldFont, daySize, black, bigWidth + dayGap, 208, c.Lang.Day},
		{italicFont, 19, black, 0, 279, c.InvasionDuration},
		{boldFont, 32, black, 0, 327, c.Lang.SinceInvasion},
		{boldFont, 32, black, 0, 372, fmt.Sprintf("%s (%s)", c.Lang.InWar, c.InvasionStart.Format("02.01.2006"))},
		{boldFont, 32, red, 0, 434, fmt.Sprintf("%s (%s)", c.Lang.CrimeaDay(c.WarDay), c.WarStart.Format("02.01.2006"))},
		{italicFont, 19, red, 0, 477, c.WarDuration},
	}

	// The width grows if the text does not fit the base layout.
	width := float64(baseWidth)
	faces := make([]font.Face, len(lines))
	defer func() {
		for _, f := range faces {
			if f != nil {
				_ = f.Close()
			}
		}
	}()
	for i, l := range lines {
		f, err := newFace(l.font, l.size)
		if err != nil {
			return nil, err
		}
		faces[i] = f
		right := margin + l.x + float64(font.MeasureString(f, l.text))/64/Scale + margin
		width = max(width, right)
	}

	img := image.NewRGBA(image.Rect(0, 0, int(width*Scale), baseHeight*Scale))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)

	for i, l := range lines {
		d := font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(l.color),
			Face: faces[i],
			Dot:  fixed.P(int((margin+l.x)*Scale), int(l.baseline*Scale)),
		}
		d.DrawString(l.text)
	}

	// The bot link in the top right corner.
	linkFace, err := newFace(regularFont, linkSize)
	if err != nil {
		return nil, err
	}
	defer func() { _ = linkFace.Close() }()
	d := font.Drawer{Dst: img, Src: image.NewUniform(linkGrey), Face: linkFace}
	d.Dot = fixed.P(int((width-margin)*Scale)-d.MeasureString(BotLink).Round(), 37*Scale)
	d.DrawString(BotLink)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// measure returns the text width in base layout pixels.
func measure(f *opentype.Font, size float64, text string) (float64, error) {
	face, err := newFace(f, size)
	if err != nil {
		return 0, err
	}
	defer func() { _ = face.Close() }()
	return float64(font.MeasureString(face, text)) / 64 / Scale, nil
}

func newFace(f *opentype.Font, size float64) (font.Face, error) {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size * Scale, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, fmt.Errorf("create font face: %w", err)
	}
	return face, nil
}

func mustParse(ttf []byte) *opentype.Font {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(err)
	}
	return f
}

// ForDate collects the image data as of now, with texts in the language l.
func ForDate(now time.Time, l *Lang) Card {
	return Card{
		Lang:             l,
		Date:             now.In(util.Kyiv),
		InvasionDay:      util.DayNumber(util.InvasionStart, now),
		InvasionDuration: l.Duration(util.Lasted(util.InvasionStart, now)),
		WarDay:           util.DayNumber(util.WarStart, now),
		WarDuration:      l.Duration(util.Lasted(util.WarStart, now)),
		InvasionStart:    util.InvasionStart,
		WarStart:         util.WarStart,
	}
}
