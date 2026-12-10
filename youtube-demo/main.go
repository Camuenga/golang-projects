package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Edw590/go-wolfram"
	"github.com/joho/godotenv"
	"github.com/shomali11/slacker"
	"github.com/tidwall/gjson"

	"log"
	"os"

	witai "github.com/wit-ai/wit-go/v2"
)

func main() {

	godotenv.Load(".env")

	bot := slacker.NewClient(os.Getenv("SLACK_BOT_TOKEN"), os.Getenv("SLACK_APP_TOKEN"))

	client := witai.NewClient(os.Getenv("WIT_AI_TOKEN"))

	wolframClient := &wolfram.Client{AppID: os.Getenv("WOLFRAM_APP_ID")}

	bot.Command("query for bot - <message>", &slacker.CommandDefinition{
		Description: "Send any question to Wolfram",
		Examples: []string{
			"query for bot - What is the capital of india",
		},
		Handler: func(
			botCtx slacker.BotContext,
			request slacker.Request,
			response slacker.ResponseWriter,
		) {
			query := request.Param("message")
			msg, _ := client.Parse(&witai.MessageRequest{
				Query: query,
			})
			data, _ := json.MarshalIndent(msg, "", "     ")
			rough := string(data[:])
			value := gjson.Get(rough, "entities.wit$search_query:search_query.0.value")
			answer := value.String()
			res, err := wolframClient.GetSpokentAnswerQuery(answer, wolfram.Metric, 1000)

			if err != nil {
				fmt.Println("there is an error")
			}

			fmt.Println(value)
			response.Reply(res)
		},
	})

	go printCommandEvents(bot.CommandEvents())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := bot.Listen(ctx)

	if err != nil {
		log.Fatal(err)
	}
}

func printCommandEvents(analyticsChannel <-chan *slacker.CommandEvent) {
	for event := range analyticsChannel {
		fmt.Println("Command Events")
		fmt.Println(event.Timestamp)
		fmt.Println(event.Command)
		fmt.Println(event.Parameters)
		fmt.Println(event.Event)
		fmt.Println()
	}
}
