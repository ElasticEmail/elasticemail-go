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

	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) // optional, defaults to now

	result, httpRes, err := client.StatisticsAPI.StatisticsGet(ctx).
		From(from).
		To(to).
		Execute()
	if err != nil {
		fail(err, httpRes)
	}
	stats := result.GetData()
	fmt.Println("Statistics from 2026-11-01 to 2026-11-30")
	fmt.Println("Recipients:", stats.GetRecipients())
	fmt.Println("Delivered:", stats.GetDelivered())
	fmt.Println("Opened:", stats.GetOpened())
	fmt.Println("Clicked:", stats.GetClicked())
	fmt.Println("Bounced:", stats.GetBounced())
	fmt.Println("Unsubscribed:", stats.GetUnsubscribed())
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
