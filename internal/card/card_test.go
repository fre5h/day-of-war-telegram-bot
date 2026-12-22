package card

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"testing"
	"time"

	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

func TestForDate(t *testing.T) {
	c := ForDate(time.Date(2026, 12, 21, 12, 0, 0, 0, util.Kyiv), Ukrainian)
	if c.InvasionDay != 1762 || c.WarDay != 4688 {
		t.Errorf("days = %d, %d", c.InvasionDay, c.WarDay)
	}
	if c.InvasionDuration != "4 роки, 9 місяців, 28 днів" || c.WarDuration != "12 років, 10 місяців, 2 дні" {
		t.Errorf("durations = %q, %q", c.InvasionDuration, c.WarDuration)
	}
}

func TestRenderPNG(t *testing.T) {
	data, err := RenderPNG(ForDate(time.Date(2026, 12, 21, 12, 0, 0, 0, util.Kyiv), Ukrainian))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != baseWidth*Scale || b.Dy() != baseHeight*Scale {
		t.Errorf("size = %v", b.Size())
	}
}

func TestRenderPNGWidensForLongText(t *testing.T) {
	c := ForDate(time.Now(), Ukrainian)
	c.InvasionDay = 1234567
	data, err := RenderPNG(c)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := png.Decode(bytes.NewReader(data))
	if img.Bounds().Dx() <= baseWidth*Scale {
		t.Errorf("width = %d, want wider than base", img.Bounds().Dx())
	}
}

func TestRenderInfographicsPNG(t *testing.T) {
	for _, now := range []time.Time{
		time.Date(2022, 2, 24, 12, 0, 0, 0, util.Kyiv),
		time.Date(2023, 10, 6, 12, 0, 0, 0, util.Kyiv),
		time.Date(2026, 12, 21, 12, 0, 0, 0, util.Kyiv),
		time.Date(2040, 1, 1, 12, 0, 0, 0, util.Kyiv),
	} {
		data, err := RenderInfographicsPNG(now, Ukrainian)
		if err != nil {
			t.Fatalf("%s: %v", now.Format(time.DateOnly), err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", now.Format(time.DateOnly), err)
		}
		if b := img.Bounds(); b.Dx() != infoWidth*infoScale || b.Dy() != infoHeight*infoScale {
			t.Errorf("%s: size = %v", now.Format(time.DateOnly), b.Size())
		}
	}
}

func TestRenderAvatarSVG(t *testing.T) {
	var svg struct {
		XMLName xml.Name `xml:"svg"`
		Width   int      `xml:"width,attr"`
		Height  int      `xml:"height,attr"`
	}
	if err := xml.Unmarshal(RenderAvatarSVG(), &svg); err != nil {
		t.Fatal(err)
	}
	if svg.Width != avatarSize || svg.Height != avatarSize {
		t.Errorf("size = %dx%d", svg.Width, svg.Height)
	}
}

func TestRenderAvatarPNG(t *testing.T) {
	data, err := RenderAvatarPNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != avatarSize || b.Dy() != avatarSize {
		t.Errorf("size = %v", b.Size())
	}
}

func TestRenderDescriptionPNG(t *testing.T) {
	data, err := RenderDescriptionPNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != descWidth || b.Dy() != descHeight {
		t.Errorf("size = %v", b.Size())
	}
}

func TestForDateEnglish(t *testing.T) {
	c := ForDate(time.Date(2026, 12, 21, 12, 0, 0, 0, util.Kyiv), English)
	if c.InvasionDuration != "4 years, 9 months, 28 days" || c.WarDuration != "12 years, 10 months, 2 days" {
		t.Errorf("durations = %q, %q", c.InvasionDuration, c.WarDuration)
	}
	for _, render := range []func() ([]byte, error){
		func() ([]byte, error) { return RenderPNG(c) },
		func() ([]byte, error) { return RenderInfographicsPNG(c.Date, English) },
	} {
		if _, err := render(); err != nil {
			t.Fatal(err)
		}
	}
}
