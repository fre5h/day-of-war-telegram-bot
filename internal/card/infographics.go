package card

import (
	"image/color"
	"time"

	"golang.org/x/image/font/opentype"

	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

var (
	lightGrey  = color.RGBA{0xc8, 0xc8, 0xc8, 0xff}
	dateFormat = "02.01.2006"
)

// Wars to compare with.
var (
	WW1Start = time.Date(1914, time.July, 28, 0, 0, 0, 0, util.Kyiv)
	WW1End   = time.Date(1918, time.November, 11, 0, 0, 0, 0, util.Kyiv)
	WW2Start = time.Date(1939, time.September, 1, 0, 0, 0, 0, util.Kyiv)
	WW2End   = time.Date(1945, time.September, 2, 0, 0, 0, 0, util.Kyiv)
	AfgStart = time.Date(1979, time.December, 25, 0, 0, 0, 0, util.Kyiv)
	AfgEnd   = time.Date(1989, time.February, 15, 0, 0, 0, 0, util.Kyiv)
)

// Infographics layout (coordinates in pixels at infoScale = 1):
// text at the top, timelines below it, totals to the right of the timelines.
const (
	infoWidth  = summaryX + 230 + infoMargin // the totals column is up to 230 px wide
	infoHeight = rowWar + 87                 // room for the two lines under the last timeline and the margin
	infoScale  = 1

	infoMargin = 30

	chartXMin  = 80  // start of all timelines
	chartXMax  = 880 // rightmost point of the longest timeline
	summaryX   = 950
	rowWW1     = 450
	rowStep    = 120 // the same distance between all timelines
	rowWW2     = rowWW1 + rowStep
	rowAfg     = rowWW2 + rowStep
	rowInv     = rowAfg + rowStep + subLabels // the Afghanistan timeline has two lines of text below it
	rowWar     = rowInv + rowStep
	subLabels  = 52 // room for two lines of text below a timeline
	titleShift = 58 // how far a timeline title sits above the timeline
	dottedEndY = rowWar - 15

	lineWidth  = 3
	markerSize = 16
	labelSize  = 18
)

// RenderInfographicsPNG draws a comparison of war durations as of now, with texts in the language l.
func RenderInfographicsPNG(now time.Time, l *Lang) ([]byte, error) {
	today := now.In(util.Kyiv)
	c := newCanvas(infoWidth, infoHeight, infoScale)

	// span is the number of days from a to b, used for timeline lengths.
	span := func(a, b time.Time) float64 { return float64(util.DayNumber(a, b) - 1) }

	ww1, ww2, afg := span(WW1Start, WW1End), span(WW2Start, WW2End), span(AfgStart, AfgEnd)
	inv, war := span(util.InvasionStart, today), span(util.WarStart, today)
	preInv := span(util.WarStart, util.InvasionStart)

	// One scale for all timelines, so they can be compared; all start at x0.
	pxPerDay := (chartXMax - chartXMin) / max(ww1, ww2, afg, war)
	x0 := float64(chartXMin)
	x := func(days float64) float64 { return x0 + days*pxPerDay }

	xWW1, xWW2, xAfg, xToday := x(ww1), x(ww2), x(afg), x(inv)
	xWarToday, xWarInv := x(war), x(preInv)

	// Dotted lines to compare the ends of the wars with today.
	c.dashedVLine(lightGrey, 1.5, xWW1, rowWW1, dottedEndY, 4, 4)
	c.dashedVLine(lightGrey, 1.5, xWW2, rowWW2, dottedEndY, 4, 4)
	c.dashedVLine(lightGrey, 1.5, xAfg, rowAfg, dottedEndY, 4, 4)
	c.dashedVLine(lightGrey, 1.5, xToday, rowWW1, rowInv, 4, 4)

	// Timelines.
	c.line(red, lineWidth, point{x0, rowWW1}, point{xWW1, rowWW1})
	c.triangle(red, x0, rowWW1, markerSize)
	c.circle(red, xWW1, rowWW1, 7)

	c.line(red, lineWidth, point{x0, rowWW2}, point{xWW2, rowWW2})
	c.triangle(red, x0, rowWW2, markerSize)
	c.circle(red, xWW2, rowWW2, 7)

	c.line(red, lineWidth, point{x0, rowAfg}, point{xAfg, rowAfg})
	c.triangle(red, x0, rowAfg, markerSize)
	c.circle(red, xAfg, rowAfg, 7)

	c.line(red, lineWidth, point{x0, rowInv}, point{xToday, rowInv})
	c.triangle(red, x0, rowInv, markerSize)

	c.line(red, lineWidth, point{x0, rowWar}, point{xWarToday, rowWar})
	c.triangle(red, x0, rowWar, markerSize)
	c.diamond(red, xWarInv, rowWar, 8)

	invDay := util.DayNumber(util.InvasionStart, today)
	warDay := util.DayNumber(util.WarStart, today)

	type label struct {
		f     fontRef
		size  float64
		col   color.Color
		x, y  float64
		align align
		text  string
		bg    bool // white backing, so dotted lines do not cross the text
	}
	labelsAt := func(x, row float64, above string, below ...string) []label {
		ls := []label{{regular, labelSize, black, x, row - 17, alignCenter, above, true}}
		for i, b := range below {
			ls = append(ls, label{italic, labelSize, black, x, row + 35 + float64(i)*22, alignCenter, b, true})
		}
		return ls
	}
	summary := func(row float64, days int, d util.Duration) []label {
		return []label{
			{regular, 28, black, summaryX, row - 4, alignLeft, l.Days(days), false},
			{italic, labelSize, black, summaryX, row + 26, alignLeft, l.Duration(d), false},
		}
	}

	bigNumber := l.DayNumber(invDay)
	bigWidth, err := c.measure(boldFont, 150, bigNumber)
	if err != nil {
		return nil, err
	}

	dateWidth, err := c.measure(regularFont, labelSize, today.Format(dateFormat))
	if err != nil {
		return nil, err
	}
	// Timeline titles are aligned with the left edge of the start date label.
	titleX := x0 - dateWidth/2

	labels := []label{
		{regular, 22, linkGrey, infoWidth - infoMargin, 40, alignRight, BotLink, false},

		// Text at the top.
		{regular, 30, black, infoMargin + 2, 50, alignLeft, today.Format(dateFormat), false},
		{bold, 150, black, infoMargin - 2, 202, alignLeft, bigNumber, false},
		{bold, 78, black, infoMargin + bigWidth + 24, 202, alignLeft, l.Day, false},
		{bold, 31, black, infoMargin, 242, alignLeft, l.SinceInvasion, false},
		{bold, 31, black, infoMargin, 277, alignLeft, l.InWar, false},
		{bold, 31, red, infoMargin, 327, alignLeft, l.CrimeaDay(warDay), false},

		// Timeline titles.
		{bold, 21, black, titleX, rowWW1 - titleShift, alignLeft, l.WW1, true},
		{bold, 21, black, titleX, rowWW2 - titleShift, alignLeft, l.WW2, true},
		{bold, 21, black, titleX, rowAfg - titleShift, alignLeft, l.Afghanistan, true},
		{bold, 21, black, titleX, rowInv - titleShift, alignLeft, l.Invasion, true},
		{bold, 21, black, titleX, rowWar - titleShift, alignLeft, l.War, true},
	}
	// Labels of two neighbouring timeline points: if they overlap, today's label
	// moves right, and if there is no room there, both move left.
	labelPair := func(prev, x float64) (float64, float64) {
		x = min(max(x, prev+dateWidth+12), summaryX-20-dateWidth/2)
		return min(prev, x-dateWidth-12), x
	}
	invStartLabel, invTodayLabel := labelPair(x0, xToday)
	warInvLabel, warTodayLabel := labelPair(xWarInv, xWarToday)

	labels = append(labels, labelsAt(x0, rowWW1, WW1Start.Format(dateFormat))...)
	labels = append(labels, labelsAt(xWW1, rowWW1, WW1End.Format(dateFormat))...)
	labels = append(labels, labelsAt(x0, rowWW2, WW2Start.Format(dateFormat))...)
	labels = append(labels, labelsAt(xWW2, rowWW2, WW2End.Format(dateFormat))...)
	labels = append(labels, labelsAt(x0, rowAfg, AfgStart.Format(dateFormat))...)
	// Too wide to center under the start date: the first line is left-aligned
	// with the date, the second one is centered under the first.
	afgLine1, afgLine2 := l.AfghanistanLabel[0], l.AfghanistanLabel[1]
	afgWidth, err := c.measure(italicFont, labelSize, afgLine1)
	if err != nil {
		return nil, err
	}
	labels = append(labels,
		label{italic, labelSize, black, titleX, rowAfg + 35, alignLeft, afgLine1, true},
		label{italic, labelSize, black, titleX + afgWidth/2, rowAfg + 57, alignCenter, afgLine2, true},
	)
	labels = append(labels, labelsAt(xAfg, rowAfg, AfgEnd.Format(dateFormat))...)
	labels = append(labels, labelsAt(invStartLabel, rowInv, util.InvasionStart.Format(dateFormat))...)
	labels = append(labels, labelsAt(invTodayLabel, rowInv, today.Format(dateFormat))...)
	labels = append(labels, labelsAt(x0, rowWar, util.WarStart.Format(dateFormat), l.CrimeaLabel[:]...)...)
	labels = append(labels, labelsAt(warInvLabel, rowWar, util.InvasionStart.Format(dateFormat), l.InvasionLabel[:]...)...)
	labels = append(labels, labelsAt(warTodayLabel, rowWar, today.Format(dateFormat))...)

	labels = append(labels, summary(rowWW1, util.DayNumber(WW1Start, WW1End), util.Lasted(WW1Start, WW1End))...)
	labels = append(labels, summary(rowWW2, util.DayNumber(WW2Start, WW2End), util.Lasted(WW2Start, WW2End))...)
	labels = append(labels, summary(rowAfg, util.DayNumber(AfgStart, AfgEnd), util.Lasted(AfgStart, AfgEnd))...)
	labels = append(labels, summary(rowInv, invDay, util.Lasted(util.InvasionStart, today))...)
	labels = append(labels, summary(rowWar, warDay, util.Lasted(util.WarStart, today))...)

	for _, l := range labels {
		if l.bg {
			w, err := c.measure(l.f.font(), l.size, l.text)
			if err != nil {
				return nil, err
			}
			left := l.x
			if l.align == alignCenter {
				left -= w / 2
			}
			c.rect(color.White, left-4, l.y-l.size*0.8, left+w+4, l.y+l.size*0.3)
		}
		if err := c.text(l.f.font(), l.size, l.col, l.x, l.y, l.align, l.text); err != nil {
			return nil, err
		}
	}
	return c.png()
}

// fontRef is a font style.
type fontRef int

const (
	regular fontRef = iota
	bold
	italic
)

func (r fontRef) font() *opentype.Font {
	switch r {
	case bold:
		return boldFont
	case italic:
		return italicFont
	}
	return regularFont
}
