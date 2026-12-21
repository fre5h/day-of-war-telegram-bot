// Command bootstrap is the Telegram bot for AWS Lambda (runtime provided.al2023).
package main

import (
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/fre5h/day-of-war-telegram-bot/internal/bot"
	"github.com/fre5h/day-of-war-telegram-bot/internal/telegram"
)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is not set")
	}

	h := &bot.Handler{
		Sender:      telegram.NewClient(token),
		SecretToken: os.Getenv("TELEGRAM_WEBHOOK_SECRET"),
	}

	lambda.Start(h.Handle)
}
