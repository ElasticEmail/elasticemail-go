# Add Contacts

This guide walks you through adding contacts to your account using the Elastic Email Go library.

*Required Access Level: ModifyContacts*

## What's a contact?

When using Elastic Email, you send emails to contacts: the recipients who receive your emails. Contacts can be grouped into lists and segments.

## Preparation

Install Go 1.18 or later.

Create a project and add the Elastic Email Go library:

```bash
mkdir ee-example && cd ee-example
go mod init example.com/ee-example
go get github.com/elasticemail/elasticemail-go/v5@latest
```

Create a file named `addContacts.go` and open it in your editor.

Create an API key in your [API settings](https://app.elasticemail.com/marketing/settings/new/manage-api) with at least the access level above, and export it:

```bash
export ELASTICEMAIL_API_KEY="your-api-key"
```

## Let's dig into the code

The first line, `//go:build ignore`, lets this file live next to the other examples in the repository. `go run addContacts.go` still runs it.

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

Describe each contact: email address, status and optional details such as first and last name.

```go
contact := ElasticEmail.NewContactToAdd("johnsmith@domain.com")
contact.SetStatus(ElasticEmail.CONTACTSTATUS_ACTIVE)
contact.SetFirstName("John")
contact.SetLastName("Smith")
```

Put the contacts together with, optionally, the names of the lists to add them to. Without list names the contacts are added to your account only.

```go
contacts := ElasticEmail.NewContactsToAdd([]ElasticEmail.ContactToAdd{*contact})
contacts.SetListNames([]string{"New list"})
```

Call `ContactsAPI.ContactsPost` and print the added contacts from the response's `data`.

```go
result, httpRes, err := client.ContactsAPI.ContactsPost(ctx).
	ContactsToAdd(*contacts).
	Execute()
if err != nil {
	fail(err, httpRes)
}
out, _ := json.MarshalIndent(result.GetData(), "", "  ")
fmt.Println(string(out))
```

`fail` prints the HTTP status and the problem `code` and `detail` Elastic Email returned (or the network error) and exits.

## The whole code to copy and paste

```go
//go:build ignore

// Add Contacts
// Adds a contact to the list "New list". One call takes up to 1000 contacts.
//
// Required access level: ModifyContacts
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

	contact := ElasticEmail.NewContactToAdd("johnsmith@domain.com")
	contact.SetStatus(ElasticEmail.CONTACTSTATUS_ACTIVE)
	contact.SetFirstName("John")
	contact.SetLastName("Smith")

	contacts := ElasticEmail.NewContactsToAdd([]ElasticEmail.ContactToAdd{*contact})
	contacts.SetListNames([]string{"New list"})

	result, httpRes, err := client.ContactsAPI.ContactsPost(ctx).
		ContactsToAdd(*contacts).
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
```

## Run the code

```bash
go run addContacts.go
```
