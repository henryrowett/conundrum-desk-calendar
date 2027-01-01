package sms

import (
	"context"
	"countdown/rounds"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/twilio/twilio-go"
	twil "github.com/twilio/twilio-go/rest/api/v2010"
)

type Twilio struct{}

// Deprecated
// migrated sms services to AWS SMS
func (t *Twilio) Send(_ context.Context, letters, numbers, conundrum rounds.Result) error {
	body := smsBody(letters, numbers, conundrum)

	// read token from env
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	accountSid := os.Getenv("TWILIO_ACCOUNT_SID")
	recipients := os.Getenv("NUMBERS")

	numbersArray := strings.Split(recipients, ",")

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSid,
		Password: authToken,
	})

	for _, n := range numbersArray {
		params := &twil.CreateMessageParams{}
		params.SetTo(n)
		params.SetFrom("+1 445 545 2603")
		params.SetBody(body)

		resp, err := client.Api.CreateMessage(params)
		if err != nil {
			fmt.Println(err.Error())
		} else {
			response, _ := json.Marshal(*resp)
			fmt.Println("Response: " + string(response))
		}
	}

	return nil
}
