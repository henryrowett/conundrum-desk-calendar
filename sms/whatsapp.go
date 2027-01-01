package sms

import (
	"context"
	"countdown/rounds"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/socialmessaging"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// the whatsapp number registered in aws end user messaging social
	whatsAppPhoneNumberID = "phone-number-id-dbd61e8ff51d4aba95d9227e93084fc5"
	// the approved meta message template and its language
	whatsAppTemplate = "countdown"
	whatsAppLanguage = "en_GB"
	// the meta api version used in the aws docs, newer versions
	// are rejected with "Invalid message version" until aws adopts them
	metaAPIVersion = "v20.0"
)

type WhatsApp struct{}

// uses aws end user messaging social to send the countdown
// whatsapp template, filling its variables with the puzzles.
// the following env variables are required to be set
// - AWS_ACCESS_KEY_ID
// - AWS_SECRET_ACCESS_KEY
// - NUMBERS
func (w *WhatsApp) Send(ctx context.Context, letters, numbers, conundrum rounds.Result) error {
	// the variables of the whatsapp template, in order
	now := time.Now()
	params := []string{
		now.Format("02/01/2006"),
		strconv.Itoa(now.YearDay()),
		letters.Today,
		numbers.Today,
		conundrum.Today,
		letters.Yesterday,
		numbers.Yesterday,
		conundrum.Yesterday,
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-2"))
	if err != nil {
		return err
	}

	svc := socialmessaging.NewFromConfig(cfg)

	recipients := strings.Split(os.Getenv("NUMBERS"), ",")

	for _, n := range recipients {
		msg, err := templateMessage(n, params)
		if err != nil {
			return err
		}

		rsp, err := svc.SendWhatsAppMessage(ctx, &socialmessaging.SendWhatsAppMessageInput{
			Message:                  msg,
			MetaApiVersion:           aws.String(metaAPIVersion),
			OriginationPhoneNumberId: aws.String(whatsAppPhoneNumberID),
		})
		if err != nil {
			return err
		}

		fmt.Println(aws.ToString(rsp.MessageId))
	}

	return nil
}

// templateMessage builds a whatsapp cloud api template message, see
// https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages
func templateMessage(to string, params []string) ([]byte, error) {
	type parameter struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}

	parameters := make([]parameter, len(params))
	for i, p := range params {
		parameters[i] = parameter{Type: "text", Text: p}
	}

	return json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"to":                to,
		"type":              "template",
		"template": map[string]any{
			"name":     whatsAppTemplate,
			"language": map[string]string{"code": whatsAppLanguage},
			"components": []map[string]any{
				{"type": "body", "parameters": parameters},
			},
		},
	})
}
