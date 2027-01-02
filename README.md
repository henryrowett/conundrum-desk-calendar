### Countdown Desk Calendar
My parents used to get Countdown Desk Calendar but it is no longer being published :sadpanda:

This lil number generates a letters round, a numbers round and a conundrum for each day of the year.

The puzzles are placed into the `countdown` WhatsApp template and sent to the numbers specified in `NUMBERS` env variable using [AWS End User Messaging Social](https://aws.amazon.com/end-user-messaging/).

The puzzle is sent daily at 06:39.

### Implementation
The letters puzzle selects a random word from the set, buffs it with random letters and shuffles the letters.

The conundrum selects a random word from the set and shuffles the letters.

The numbers round generates 2 large and 4 small numbers and brute-forces using a depth-first search to reach the target. 

The puzzles are pseudo-random. `randn` is seeded with the year date of the puzzle and therefore the previous days solution can be re-generated simply by using `time.Now().Add(-1*time.Hour*24)` to seed. 

### Infrastructure
The AWS config lives in `terraform/`. State is kept in S3 as this repo is public, so create the bucket once:
```sh
aws s3api create-bucket --bucket countdown-desk-calendar-tfstate --region eu-west-2 \
  --create-bucket-configuration LocationConstraint=eu-west-2
aws s3api put-bucket-versioning --bucket countdown-desk-calendar-tfstate \
  --versioning-configuration Status=Enabled
```

Then from `terraform/`, with admin credentials for the account:
```sh
terraform init
terraform plan -var iam_user_name=<user> -var sms_sender_id=<sender id> -var sms_type=<Promotional|Transactional>
terraform apply -var iam_user_name=<user> -var sms_sender_id=<sender id> -var sms_type=<Promotional|Transactional>
```

The following can't be managed by terraform and are set up in the console:
- the WhatsApp number and business account, which are linked through Meta
- the `countdown` message template, which is approved by Meta
- the event destination of the business account (set to the `whatsapp_events_topic_arn` output) and the email subscription to that topic
- the IAM user's access keys, so the secret stays out of the state

### todo
- change from numbers to whatsapp
