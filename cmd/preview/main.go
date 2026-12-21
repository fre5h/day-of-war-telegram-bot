// Command preview saves the /day or /infographics image to a file to view it locally.
//
//	go run ./cmd/preview [-kind day|infographics] [-lang uk|en] [-date 2026-12-21] [-o day.png]
package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/fre5h/day-of-war-telegram-bot/internal/card"
	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

func main() {
	date := flag.String("date", "", "date in YYYY-MM-DD format (default: today)")
	kind := flag.String("kind", "day", "image: day or infographics")
	lang := flag.String("lang", "uk", "language: uk or en")
	out := flag.String("o", "", "output file (default: <kind>.png)")

	flag.Parse()

	now := time.Now()
	if *date != "" {
		t, err := time.ParseInLocation(time.DateOnly, *date, util.Kyiv)
		if err != nil {
			log.Fatal(err)
		}
		now = t.Add(12 * time.Hour)
	}

	l := card.Ukrainian

	switch *lang {
	case "uk":
	case "en":
		l = card.English
	default:
		log.Fatalf("unknown language %q", *lang)
	}

	if *out == "" {
		*out = *kind + ".png"
		if *lang != "uk" {
			*out = *kind + "_" + *lang + ".png"
		}
	}

	var img []byte
	var err error

	switch *kind {
	case "day":
		img, err = card.RenderPNG(card.ForDate(now, l))
	case "infographics":
		img, err = card.RenderInfographicsPNG(now, l)
	default:
		log.Fatalf("unknown kind %q", *kind)
	}

	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(*out, img, 0o644); err != nil {
		log.Fatal(err)
	}

	log.Printf("saved %s", *out)
}
