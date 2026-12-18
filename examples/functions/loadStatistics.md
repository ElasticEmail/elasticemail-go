# Load Statistics

This guide walks you through loading your account statistics using the Elastic Email Go library.

*Required Access Level: ViewReports*

## What are statistics?

Elastic Email keeps delivery statistics for everything you send: emails sent, delivered, opened, clicked, bounced, unsubscribed and more.

## Preparation

Install Go 1.18 or later.

Create a project and add the Elastic Email Go library:

```bash
mkdir ee-example && cd ee-example
go mod init example.com/ee-example
go get github.com/elasticemail/elasticemail-go/v5@latest
```

Create a file named `loadStatistics.go` and open it in your editor.

Create an API key in your [API settings](https://app.elasticemail.com/marketing/settings/new/manage-api) with at least the access level above, and export it:

```bash
export ELASTICEMAIL_API_KEY="your-api-key"
```

## Let's dig into the code

The first line, `//go:build ignore`, lets this file live next to the other examples in the repository. `go run loadStatistics.go` still runs it.

Read the API key from the environment and create the client. The key travels in the request context, so every call takes `ctx`:

```go
apiKey := os.Getenv("ELASTICEMAIL_API_KEY")
if apiKey == "" {
	log.Fatal("ELASTICEMAIL_API_KEY is not set. Export your Elastic Email API key first.")
}

client := ElasticEmail.NewAPIClient(ElasticEmail.NewConfiguration())
ctx := context.WithValue(context.Background(), ElasticEmail.ContextAPIKeys,
	map[string]ElasticEmail.APIKey{
		"apikey": {Key: apiKey},
	})
```

Pick the dates. `From` is required, `To` is optional.

```go
from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) // optional, defaults to now
```

Call `StatisticsAPI.StatisticsGet` with the start and end date, and print the totals from the response's `data`.

```go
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
```

`fail` prints the HTTP status and the problem `code` and `detail` Elastic Email returned (or the network error) and exits.

## The whole code to copy and paste

```go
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
```

## Run the code

```bash
go run loadStatistics.go
```
