//go:build ignore

// Send Transactional Emails With Attachment
// Sends a transactional email with invoice.pdf (from the current directory) attached.
// Passes an Idempotency-Key so the send is safe to retry.
//
// Required access level: SendHttp
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	ElasticEmail "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	apiKey := os.Getenv("ELASTICEMAIL_API_KEY")
	if apiKey == "" {
		log.Fatal("ELASTICEMAIL_API_KEY is not set. Export your Elastic Email API key first.")
	}

	client := ElasticEmail.NewAPIClient(ElasticEmail.NewConfiguration())
	ctx := context.WithValue(context.Background(), ElasticEmail.ContextAPIKeys,
		map[string]ElasticEmail.APIKey{
			"apikey": {Key: apiKey},
		})

	file, err := os.Open("invoice.pdf")
	if err != nil {
		fmt.Println("Attachment file not found: invoice.pdf. Skipping send.")
		return
	}

	html := ElasticEmail.NewEmailBodyPart(ElasticEmail.EMAILBODYTYPE_HTML)
	html.SetContent("<strong>Mail content.</strong>")
	html.SetCharset("utf-8")
	text := ElasticEmail.NewEmailBodyPart(ElasticEmail.EMAILBODYTYPE_PLAIN_TEXT)
	text.SetContent("Mail content.")
	text.SetCharset("utf-8")

	content := ElasticEmail.NewEmailContent()
	content.SetFrom("myemail@domain.com")
	content.SetReplyTo("myemail@domain.com")
	content.SetSubject("Example transactional email with attachment")
	content.SetBody([]ElasticEmail.EmailBodyPart{*html, *text})

	recipients := ElasticEmail.NewTransactionalEmailRecipients([]string{"johnsmith@domain.com"})
	message := ElasticEmail.NewTransactionalEmail(*recipients, *content)

	// One key per logical send. Reuse it only to retry this same message.
	key := newIdempotencyKey()

	result, httpRes, err := client.EmailsAPI.EmailsTransactionalWithAttachmentsPost(ctx).
		Message(*message).
		Attachments([]*os.File{file}).
		IdempotencyKey(key).
		Execute()
	if err != nil {
		fail(err, httpRes)
	}
	sent := result.GetData()
	fmt.Printf("Sent. TransactionID: %s, MessageID: %s, Idempotency-Key: %s\n",
		sent.GetTransactionId(), sent.GetMessageId(), key)
}

// fail prints the error returned by Elastic Email (or the network error) and exits.
// API errors are problem+json: the HTTP status, a stable code and a detail.
func fail(err error, httpRes *http.Response) {
	var apiErr *ElasticEmail.GenericOpenAPIError
	if errors.As(err, &apiErr) && httpRes != nil {
		if problem, ok := apiErr.Model().(ElasticEmail.Api5Problem); ok {
			log.Fatalf("Elastic Email API error %d %s: %s", httpRes.StatusCode, problem.GetCode(), problem.GetDetail())
		}
		log.Fatalf("Elastic Email API error %d: %s", httpRes.StatusCode, apiErr.Body())
	}
	log.Fatal(err)
}

// newIdempotencyKey returns a random UUID v4. Create one per logical send and
// reuse it only to retry that same send.
func newIdempotencyKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
