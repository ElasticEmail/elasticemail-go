//go:build ignore

// Load Statistics
// Loads account statistics for November 2026.
//
// Required access level: ViewReports
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	ElasticEmail "github.com/elasticemail/elasticemail-go/v4"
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

	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) // optional, defaults to now

	result, httpRes, err := client.StatisticsAPI.StatisticsGet(ctx).
		From(from).
		To(to).
		Execute()
	if err != nil {
		fail(err, httpRes)
	}
	fmt.Println("Statistics from 2026-11-01 to 2026-11-30")
	fmt.Println("Recipients:", result.GetRecipients())
	fmt.Println("Delivered:", result.GetDelivered())
	fmt.Println("Opened:", result.GetOpened())
	fmt.Println("Clicked:", result.GetClicked())
	fmt.Println("Bounced:", result.GetBounced())
	fmt.Println("Unsubscribed:", result.GetUnsubscribed())
}

// fail prints the error returned by Elastic Email (or the network error) and exits.
func fail(err error, httpRes *http.Response) {
	var apiErr *ElasticEmail.GenericOpenAPIError
	if errors.As(err, &apiErr) && httpRes != nil {
		log.Fatalf("Elastic Email API error %d: %s", httpRes.StatusCode, apiErr.Body())
	}
	log.Fatal(err)
}
