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
