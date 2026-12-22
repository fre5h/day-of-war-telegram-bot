// Command avatar saves the bot avatar or description picture for uploading to BotFather.
//
//	go run ./cmd/avatar [-kind avatar|description] [-format png|svg] [-o assets/<kind>.<format>]
//
// The SVG avatar can also serve as the IDE project icon (.idea/icon.svg).
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/fre5h/day-of-war-telegram-bot/internal/card"
)

func main() {
	kind := flag.String("kind", "avatar", "image: avatar (/setuserpic) or description (/setdescriptionpic)")
	format := flag.String("format", "png", "png, or svg (avatar only)")
	out := flag.String("o", "", "output file (default: assets/<kind>.<format>)")

	flag.Parse()

	if *out == "" {
		*out = filepath.Join("assets", *kind+"."+*format)
	}

	var img []byte
	var err error

	switch {
	case *kind == "avatar" && *format == "svg":
		img = card.RenderAvatarSVG()
	case *format != "png":
		log.Fatalf("format %q is not supported for %q", *format, *kind)
	case *kind == "avatar":
		img, err = card.RenderAvatarPNG()
	case *kind == "description":
		img, err = card.RenderDescriptionPNG()
	default:
		log.Fatalf("unknown kind %q", *kind)
	}

	if err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(*out, img, 0o644); err != nil {
		log.Fatal(err)
	}

	log.Printf("saved %s", *out)
}
