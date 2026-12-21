// Command avatar saves the bot avatar or description picture for uploading to BotFather.
//
//	go run ./cmd/avatar [-kind avatar|description] [-o assets/<kind>.png]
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
	out := flag.String("o", "", "output file (default: assets/<kind>.png)")

	flag.Parse()

	if *out == "" {
		*out = filepath.Join("assets", *kind+".png")
	}

	var img []byte
	var err error

	switch *kind {
	case "avatar":
		img, err = card.RenderAvatarPNG()
	case "description":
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
