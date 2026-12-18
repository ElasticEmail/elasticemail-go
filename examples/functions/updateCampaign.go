//go:build ignore

// Update Campaign
// Updates the campaign "hello campaign": new name, content and recipients.
// It stays a Draft. Set another status to send it right away or on schedule.
//
// Required access level: ModifyCampaigns
package main

import (
	"context"
	"encoding/json"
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

	template := ElasticEmail.NewCampaignContent("myemail@domain.com")
	template.SetReplyTo("myemail@domain.com")
	template.SetSubject("Hello")
	template.SetTemplateName("hello_template")

	recipients := ElasticEmail.NewCampaignRecipients()
	recipients.SetListNames([]string{"my list name"})

	campaign := ElasticEmail.NewCampaignToSave(ElasticEmail.CAMPAIGNSTATUS_DRAFT, *recipients,
		[]ElasticEmail.CampaignContent{*template})
	campaign.SetName("hello campaign update")

	result, httpRes, err := client.CampaignsAPI.CampaignsByCampaignnamePut(ctx, "hello campaign").
		CampaignToSave(*campaign).
		Execute()
	if err != nil {
		fail(err, httpRes)
	}
	out, _ := json.MarshalIndent(result.GetData(), "", "  ")
	fmt.Println(string(out))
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
