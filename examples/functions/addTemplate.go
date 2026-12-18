//go:build ignore

// Add Template
// Creates the template "My new template" with an HTML and a plain-text body.
//
// Required access level: ModifyTemplates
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

	html := ElasticEmail.NewTemplateBodyPart(ElasticEmail.TEMPLATEBODYTYPE_HTML)
	html.SetContent("<strong>My template</strong>")
	html.SetCharset("utf-8")
	text := ElasticEmail.NewTemplateBodyPart(ElasticEmail.TEMPLATEBODYTYPE_PLAIN_TEXT)
	text.SetContent("My template")
	text.SetCharset("utf-8")

	template := ElasticEmail.NewTemplateToSave("My new template", ElasticEmail.TEMPLATESCOPE_PERSONAL)
	template.SetSubject("Default subject")
	template.SetBody([]ElasticEmail.TemplateBodyPart{*html, *text})

	result, httpRes, err := client.TemplatesAPI.TemplatesPost(ctx).
		TemplateToSave(*template).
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
