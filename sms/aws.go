package sms

import (
	"context"
	"countdown/rounds"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

type AWS struct{}

// uses aws sns service to send sms messages
// the following env variables are required
// to be set
// - AWS_ACCESS_KEY_ID
// - AWS_REGION
// - AWS_SDK_LOAD_CONFIG
// - AWS_SECRET_ACCESS_KEY
func (a *AWS) Send(ctx context.Context, letters, numbers, conundrum rounds.Result) error {
	body := smsBody(letters, numbers, conundrum)

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-2"))
	if err != nil {
		return err
	}

	svc := sns.NewFromConfig(cfg)

	recipients := strings.Split(os.Getenv("NUMBERS"), ",")

	for _, n := range recipients {
		req := &sns.PublishInput{
			Message:     aws.String(body),
			PhoneNumber: aws.String(n),
		}
		rsp, err := svc.Publish(ctx, req)
		if err != nil {
			return err
		}

		fmt.Println(aws.ToString(rsp.MessageId))
	}

	return nil
}
