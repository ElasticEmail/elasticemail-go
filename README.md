<!-- BEGIN GENERATED:logo -->
<div align="center">

<img src=".github/ee-logo.png" alt="Elastic Email" width="96" />
<!-- END GENERATED:logo -->

# Elastic Email Go SDK

<!-- BEGIN GENERATED:header -->
The official Go client library for the [Elastic Email](https://elasticemail.com) REST API v5.

[![Go module](https://img.shields.io/github/v/tag/ElasticEmail/elasticemail-go?logo=go&logoColor=white&label=Go&color=00ADD8)](https://pkg.go.dev/github.com/elasticemail/elasticemail-go/v5)
[![Go Reference](https://pkg.go.dev/badge/github.com/elasticemail/elasticemail-go/v5.svg)](https://pkg.go.dev/github.com/elasticemail/elasticemail-go/v5)
[![Go version](https://img.shields.io/badge/Go-1.18%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/doc/devel/release)
[![API](https://img.shields.io/badge/API-v5-0A7BBB)](https://docs.elasticemail.com/docs/api-reference/v5)
[![OpenAPI Generator](https://img.shields.io/badge/generated%20by-OpenAPI%20Generator-6BA539?logo=openapiinitiative&logoColor=white)](https://openapi-generator.tech)
[![MCP](https://img.shields.io/badge/MCP-compatible-5A45FF)](#use-with-ai-agents)
[![License: MIT](https://img.shields.io/github/license/ElasticEmail/elasticemail-go?color=yellow)](LICENSE)

[![Latest release](https://img.shields.io/github/v/release/ElasticEmail/elasticemail-go?logo=github&label=release)](https://github.com/ElasticEmail/elasticemail-go/releases)
[![Last commit](https://img.shields.io/github/last-commit/ElasticEmail/elasticemail-go?logo=github)](https://github.com/ElasticEmail/elasticemail-go/commits/master)
[![Open issues](https://img.shields.io/github/issues/ElasticEmail/elasticemail-go?logo=github)](https://github.com/ElasticEmail/elasticemail-go/issues)
[![GitHub stars](https://img.shields.io/github/stars/ElasticEmail/elasticemail-go?style=flat&logo=github)](https://github.com/ElasticEmail/elasticemail-go/stargazers)

[What it does](#what-it-does) •
[Installation](#installation) •
[Quick start](#quick-start) •
[Examples](#more-examples) •
[API reference](#api-reference) •
[Models](#models) •
[Contributing](#contributing)

</div>

---
<!-- END GENERATED:header -->

<p align="center">
  <img src=".github/quickstart.gif" alt="Sending a transactional email and loading delivery statistics with the Elastic Email Go SDK" width="820" />
</p>

## What it does

Elastic Email sends email for businesses: the receipts, password resets and other messages an app sends one at a time, and the newsletters and campaigns that go out to a whole contact list.

This library lets your own software use Elastic Email without anyone opening the Elastic Email app. It could send an order confirmation the moment someone buys, add every new sign-up to a mailing list, pause a campaign when a product sells out, or put last week's open and click numbers on your company dashboard.

You'll need an Elastic Email account with an API key, and someone comfortable writing Go. If you'd rather have an AI assistant such as Claude do this work, see [Use with AI agents](#use-with-ai-agents). That route needs no programming.

## What you can do

You can send one email or thousands, with your own content or a saved template, and attach files. Every send gets a transaction ID that you can use later to see what happened to it.

Contacts can be added, updated, imported from a CSV file and exported. You can group them into lists, or into segments that follow a rule, such as everyone who opened an email in the last 30 days. Campaigns go out to those lists and segments, and you can schedule them, pause them or split-test versions against each other.

Statistics show how many emails were delivered, opened, clicked or bounced, for the whole account or for one campaign, and the event log has the same detail for each message. Addresses that bounced or unsubscribed go on a suppression list, so you don't email them again by mistake. You can also check that addresses are valid before you send to them.

Elastic Email can tell your software when something happens to a message, such as a delivery, an open or a bounce, by posting it to a web address you choose (a webhook). Email that arrives at your domain can be forwarded or passed to your server too.

Setup is covered as well: verifying your sending domains, managing API keys, and running sub-accounts for clients or teams.

### For Go developers

- **Transactional and bulk email.** Send single messages, bulk campaigns or CSV merge-file sends.
- **Contacts, lists and segments.** Add, update, import, export and bulk-delete contacts.
- **Campaigns and automations.** Create, update, pause and trigger automations for a contact.
- **Templates, files and attachments.** Manage templates and uploaded files.
- **Domains.** Verify sending domains and check SPF, DKIM, tracking and certificate status.
- **Safe retries.** Pass an `Idempotency-Key` on email sends so a retried request is never sent or charged twice.
- **Webhooks and inbound routes.** Receive delivery events, optionally signed with HMAC-SHA256 and sent as JSON, and route incoming mail.
- **Statistics, events and suppressions.** Track delivery, bounces, complaints and unsubscribes.
- **Subaccounts and security.** Manage subaccounts and API keys.
- **Idiomatic Go.** Every call takes a `context.Context`, uses a fluent request builder ending in `Execute()`, and has no third-party runtime dependencies.

## How it works

<p align="center">
  <img src=".github/how-it-works.svg" alt="Your app calls the Elastic Email REST API through this SDK, AI agents use the hosted MCP server, and Elastic Email posts message events to your webhook endpoint" width="900" />
</p>

Your program talks to Elastic Email through this library, using an API key. AI assistants such as Claude can do many of the same things through the Elastic Email MCP server. When something happens to a message you sent, Elastic Email can post the news straight to your server as a webhook, or your program can read it from the event log later. Webhooks can be signed, so your server can check they really came from Elastic Email.

## Requirements

| Platform | Version |
| --- | --- |
| Go | 1.18 or later, with Go modules |
| Dependencies | None beyond the Go standard library |

You'll also need an Elastic Email **API key**. You can create one in your [API settings](https://app.elasticemail.com/marketing/settings/new/manage-api). Each endpoint's documentation lists the access level it needs.

## Installation

Add the [`github.com/elasticemail/elasticemail-go/v5`](https://pkg.go.dev/github.com/elasticemail/elasticemail-go/v5) module to your project:

<!-- BEGIN GENERATED:install -->
```bash
go get github.com/elasticemail/elasticemail-go/v5@latest
```
<!-- END GENERATED:install -->

Then import it. The package name is `ElasticEmail`:

```go
import ElasticEmail "github.com/elasticemail/elasticemail-go/v5"
```

> [!NOTE]
> 5.0.0 follows the Elastic Email API v5, and the module path ends in `/v5`. Coming from `/v4`, update your imports and run `go mod tidy`. Method and model names changed with the API, so expect to update the calls too.

## Quick start

> [!IMPORTANT]
> Elastic Email only sends from verified domains. Before your first send, [verify your sending domain](https://docs.elasticemail.com/docs/verify-domain) and use an address on that domain as the sender.

### Configure the client

```go
package main

import (
	"context"
	"os"

	ElasticEmail "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	client := ElasticEmail.NewAPIClient(ElasticEmail.NewConfiguration())

	ctx := context.WithValue(context.Background(), ElasticEmail.ContextAPIKeys,
		map[string]ElasticEmail.APIKey{
			"apikey": {Key: os.Getenv("ELASTICEMAIL_API_KEY")},
		})

	// use client and ctx, see below
}
```

The API key travels in the request context (it is sent as the `X-Auth-Token` header), so pass that `ctx` to every call. The client calls `https://api.elasticemail.com/v5` by default.

> [!TIP]
> Keep your API key out of source code. Load it from an environment variable or a secrets manager.

### Send a transactional email

```go
html := ElasticEmail.NewEmailBodyPart(ElasticEmail.EMAILBODYTYPE_HTML)
html.SetContent("<h1>Hello!</h1><p>Thanks for signing up.</p>")
text := ElasticEmail.NewEmailBodyPart(ElasticEmail.EMAILBODYTYPE_PLAIN_TEXT)
text.SetContent("Hello! Thanks for signing up.")

content := ElasticEmail.NewEmailContent()
content.SetFrom("My App <no-reply@yourdomain.com>")
content.SetSubject("Welcome aboard!")
content.SetBody([]ElasticEmail.EmailBodyPart{*html, *text})

recipients := ElasticEmail.NewTransactionalEmailRecipients([]string{"john.doe@example.com"})
message := ElasticEmail.NewTransactionalEmail(*recipients, *content)

result, httpRes, err := client.EmailsAPI.EmailsTransactionalPost(ctx).
	TransactionalEmail(*message).
	Execute()
if err != nil {
	var apiErr *ElasticEmail.GenericOpenAPIError
	if errors.As(err, &apiErr) && httpRes != nil {
		// The body is application/problem+json with a stable code, e.g. validation_failed.
		if problem, ok := apiErr.Model().(ElasticEmail.Api5Problem); ok {
			log.Fatalf("Elastic Email API error %d: %s", httpRes.StatusCode, problem.GetCode())
		}
		log.Fatalf("Elastic Email API error %d: %s", httpRes.StatusCode, apiErr.Body())
	}
	log.Fatal(err)
}
sent := result.GetData()
fmt.Printf("Sent. TransactionId: %s, MessageId: %s\n", sent.GetTransactionId(), sent.GetMessageId())
```

The `from` address must use a domain you've [verified in your Elastic Email account](https://docs.elasticemail.com/docs/verify-domain).

### Retry a send safely (Idempotency-Key)

Pass an idempotency key to make a send safe to retry after a timeout or a network error. If the first request already went through, the retry gets the stored response (same `TransactionId` and `MessageId`), and nothing is sent or charged twice.

```go
key := uuid.NewString() // github.com/google/uuid: one new key per logical send

result, httpRes, err := client.EmailsAPI.EmailsTransactionalPost(ctx).
	TransactionalEmail(*message).
	IdempotencyKey(key).
	Execute()
if err != nil {
	// Timeout or 5xx: retry with the same key and the same message.
}
sent := result.GetData()
fmt.Println("HTTP", httpRes.StatusCode, "TransactionId:", sent.GetTransactionId())
```

Reuse a key only to retry the same send, with the same message, within 24 hours; `EmailsPost`, `EmailsTransactionalWithAttachmentsPost`, `EmailsWithAttachmentsPost` and `EmailsMergeFilePost` take `IdempotencyKey` too. The same key with a different message returns `422` (`idempotency_key_reused`), a retry while the first request is still running returns `409` (`idempotency_key_in_progress`), and `503` (`idempotency_key_unconfirmed`) means the key couldn't be checked, so wait for `Retry-After` and retry with the same key. Without a key, sends behave exactly as before.

### Send from a template with merge fields

```go
firstname := ElasticEmail.NewEmailMergeField("firstname")
firstname.SetValue("John")

content := ElasticEmail.NewEmailContent()
content.SetFrom("My App <no-reply@yourdomain.com>")
content.SetTemplateName("welcome-template")
content.SetMerge([]ElasticEmail.EmailMergeField{*firstname})

recipients := ElasticEmail.NewTransactionalEmailRecipients([]string{"john.doe@example.com"})
message := ElasticEmail.NewTransactionalEmail(*recipients, *content)

_, _, err := client.EmailsAPI.EmailsTransactionalPost(ctx).
	TransactionalEmail(*message).
	Execute()
```

### Using a proxy or a custom HTTP client

`Configuration.HTTPClient` accepts any `*http.Client`, so you can set timeouts, a proxy or your own transport:

```go
proxyURL, _ := url.Parse("http://myProxyUrl:80/")

cfg := ElasticEmail.NewConfiguration()
cfg.HTTPClient = &http.Client{
	Timeout:   30 * time.Second,
	Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
}
client := ElasticEmail.NewAPIClient(cfg)
```

The default client (`http.DefaultClient`) also honours the `HTTP_PROXY` and `HTTPS_PROXY` environment variables.

### Pointer helpers

Optional model fields are pointers. Use the setters (`SetSubject`, `SetMerge`, …) or the `Ptr*` helpers (`PtrString`, `PtrInt32`, `PtrBool`, `PtrTime`, …) to build values inline, and the `Get*` accessors to read them without nil checks. Every response is an envelope (`state`, `data`, `blockers`, `next_steps`, …): read the result with `GetData()`, an array plus `GetPage()` for lists.

### Create a signed webhook

Webhooks can sign every request with HMAC-SHA256 and send events as a `POST` with a JSON body. Both options are set when you create the webhook and can't be changed later. Webhooks created without them keep working as unsigned `GET` requests.

```go
events := ElasticEmail.NewWebhookEventsToAdd()
events.SetSent(true)
events.SetOpened(true)
events.SetClicked(true)

payload := ElasticEmail.NewWebhookToAdd("my-webhook", "https://your-app.example.com/webhook")
payload.SetEvents(*events)
payload.SetSigningEnabled(true)
payload.SetDeliveryMethod(ElasticEmail.WEBHOOKDELIVERY_POST_JSON)

created, _, err := client.WebhooksAPI.WebhooksPost(ctx).WebhookToAdd(*payload).Execute()
if err != nil {
	log.Fatal(err)
}
// Returned only now: store it, e.g. as ELASTICEMAIL_WEBHOOK_SECRET.
webhook := created.GetData()
fmt.Println(webhook.GetSigningSecret())
```

`SigningSecret` is returned only when the webhook is created and when you rotate it with `WebhooksAPI.WebhooksByWebhookidSecretRotatePost`, so store it right away. Each signed request carries `X-ElasticEmail-Timestamp` and `X-ElasticEmail-Signature: v1=<hex>`, where the signature is `hex(HMAC-SHA256(secret, "{timestamp}\n{METHOD}\n{path and query}\n{raw body}"))`. Verify it against the raw body before you parse the JSON, reject timestamps more than 5 minutes old, and compare in constant time. The [webhooks guide](https://github.com/ElasticEmail/elasticemail-examples/blob/main/docs/webhooks.md) and the [examples repository](https://github.com/ElasticEmail/elasticemail-examples) have ready-made handlers.

## More examples

More complete, runnable samples are in the **[Elastic Email examples repository](https://github.com/ElasticEmail/elasticemail-examples)**. It covers transactional email, SMTP, webhooks, inbound email, contacts and serverless platforms across 20+ languages and frameworks.

- 🐹 [Go examples](https://github.com/ElasticEmail/elasticemail-examples/tree/main/go-elasticemail-examples) (plain `net/http`, Chi and Gin)
- 📂 [All examples](https://github.com/ElasticEmail/elasticemail-examples)

This repository also has one small program per API operation in [`examples/`](examples/README.md). Run one with `go run sendTransactionalEmails.go` from `examples/functions`.

<details>
<summary><strong>Snippets in this repository</strong></summary>

Function ||
------------ | -------------
[addCampaign](examples/functions/addCampaign.go) | [readme](examples/functions/addCampaign.md)
[addContacts](examples/functions/addContacts.go) | [readme](examples/functions/addContacts.md)
[addList](examples/functions/addList.go) | [readme](examples/functions/addList.md)
[addTemplate](examples/functions/addTemplate.go) | [readme](examples/functions/addTemplate.md)
[deleteCampaign](examples/functions/deleteCampaign.go) | [readme](examples/functions/deleteCampaign.md)
[deleteContact](examples/functions/deleteContact.go) | [readme](examples/functions/deleteContact.md)
[deleteContacts](examples/functions/deleteContacts.go) | [readme](examples/functions/deleteContacts.md)
[deleteList](examples/functions/deleteList.go) | [readme](examples/functions/deleteList.md)
[deleteTemplate](examples/functions/deleteTemplate.go) | [readme](examples/functions/deleteTemplate.md)
[exportContacts](examples/functions/exportContacts.go) | [readme](examples/functions/exportContacts.md)
[loadCampaign](examples/functions/loadCampaign.go) | [readme](examples/functions/loadCampaign.md)
[loadCampaignsStats](examples/functions/loadCampaignsStats.go) | [readme](examples/functions/loadCampaignsStats.md)
[loadChannelsStats](examples/functions/loadChannelsStats.go) | [readme](examples/functions/loadChannelsStats.md)
[loadList](examples/functions/loadList.go) | [readme](examples/functions/loadList.md)
[loadStatistics](examples/functions/loadStatistics.go) | [readme](examples/functions/loadStatistics.md)
[loadTemplate](examples/functions/loadTemplate.go) | [readme](examples/functions/loadTemplate.md)
[sendBulkEmails](examples/functions/sendBulkEmails.go) | [readme](examples/functions/sendBulkEmails.md)
[sendTransactionalEmails](examples/functions/sendTransactionalEmails.go) | [readme](examples/functions/sendTransactionalEmails.md)
[sendTransactionalEmailsWithAttachment](examples/functions/sendTransactionalEmailsWithAttachment.go) | [readme](examples/functions/sendTransactionalEmailsWithAttachment.md)
[updateCampaign](examples/functions/updateCampaign.go) | [readme](examples/functions/updateCampaign.md)
[uploadContacts](examples/functions/uploadContacts.go) | [readme](examples/functions/uploadContacts.md)

</details>

## Authentication

| Scheme | Header | Used for |
| --- | --- | --- |
| `apikey` | `X-Auth-Token` | All API calls |

The key is passed as an entry in the `map[string]ElasticEmail.APIKey` stored under `ElasticEmail.ContextAPIKeys`, keyed by the scheme name.

## Use with AI agents

Elastic Email hosts an MCP server at `https://mcp.elasticemail.com`. Connect Claude, Cursor, VS Code or another MCP client to it and sign in with your Elastic Email account, or send an API key in the `X-Auth-Token` header. The assistant can then send email, manage contacts, lists, segments and campaigns, and read campaign statistics for you. Setup for each client is in [elasticemail-mcp-server](https://github.com/ElasticEmail/elasticemail-mcp-server).

Things to ask an agent once it's connected:

- "How did my campaigns do this month? Rank them by click rate."
- "Add jane@example.com and tom@example.com to the Newsletter list."
- "Send a test of the Spring Sale template to me at me@example.com."
- "Pause the Black Friday campaign and tell me how many people it has reached so far."

## API limits

<!-- BEGIN GENERATED:api-limits -->
- Up to **20 concurrent connections** per account. Past the rate limit the API returns `429` with the code `rate_limited`: wait the `poll.after_seconds` it gives and retry
- A request with no response for about **50 seconds** fails with a gateway error (`5xx`)
- Up to **50 recipients** per `POST /emails/transactional` and **1000 contacts or suppressions** per upload (`413` above that). For more recipients, send one bulk `POST /emails`
<!-- END GENERATED:api-limits -->

## API reference

<!-- BEGIN GENERATED:api-reference -->
All URIs are relative to `https://api.elasticemail.com/v5`. The SDK covers **130 endpoints** across 16 API services, exposed as fields on `APIClient`: `CampaignsAPI`, `ContactsAPI`, `DomainsAPI`, `EmailsAPI`, `EventsAPI`, `FilesAPI`, `InboundRoutesAPI`, `ListsAPI`, `SecurityAPI`, `SegmentsAPI`, `StatisticsAPI`, `SubAccountsAPI`, `SuppressionsAPI`, `TemplatesAPI`, `VerificationsAPI` and `WebhooksAPI`.

<details>
<summary><strong>Show all endpoints</strong></summary>

All URIs are relative to *https://api.elasticemail.com/v5*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*CampaignsAPI* | [**CampaignsAutomationByAutomationnameTriggerPost**](docs/CampaignsAPI.md#campaignsautomationbyautomationnametriggerpost) | **Post** /campaigns/automation/{automationName}/trigger | Trigger Automation for Contact
*CampaignsAPI* | [**CampaignsByCampaignnameDelete**](docs/CampaignsAPI.md#campaignsbycampaignnamedelete) | **Delete** /campaigns/{campaignName} | Delete Campaign
*CampaignsAPI* | [**CampaignsByCampaignnameGet**](docs/CampaignsAPI.md#campaignsbycampaignnameget) | **Get** /campaigns/{campaignName} | Load Campaign
*CampaignsAPI* | [**CampaignsByCampaignnamePausePut**](docs/CampaignsAPI.md#campaignsbycampaignnamepauseput) | **Put** /campaigns/{campaignName}/pause | Pause Campaign
*CampaignsAPI* | [**CampaignsByCampaignnamePut**](docs/CampaignsAPI.md#campaignsbycampaignnameput) | **Put** /campaigns/{campaignName} | Update Campaign
*CampaignsAPI* | [**CampaignsGet**](docs/CampaignsAPI.md#campaignsget) | **Get** /campaigns | List Campaigns
*CampaignsAPI* | [**CampaignsPost**](docs/CampaignsAPI.md#campaignspost) | **Post** /campaigns | Add Campaign
*ContactsAPI* | [**ContactsByEmailDelete**](docs/ContactsAPI.md#contactsbyemaildelete) | **Delete** /contacts/{email} | Delete Contact
*ContactsAPI* | [**ContactsByEmailGet**](docs/ContactsAPI.md#contactsbyemailget) | **Get** /contacts/{email} | Get Contact
*ContactsAPI* | [**ContactsByEmailHistoryGet**](docs/ContactsAPI.md#contactsbyemailhistoryget) | **Get** /contacts/{email}/history | Load Contact History
*ContactsAPI* | [**ContactsByEmailPatch**](docs/ContactsAPI.md#contactsbyemailpatch) | **Patch** /contacts/{email} | Update Contact
*ContactsAPI* | [**ContactsDeleteBy-rulePost**](docs/ContactsAPI.md#contactsdeleteby-rulepost) | **Post** /contacts/delete/by-rule | Delete Contacts by Rule
*ContactsAPI* | [**ContactsDeletePost**](docs/ContactsAPI.md#contactsdeletepost) | **Post** /contacts/delete | Delete Contacts
*ContactsAPI* | [**ContactsExportAllPost**](docs/ContactsAPI.md#contactsexportallpost) | **Post** /contacts/export/all | Export All Contacts
*ContactsAPI* | [**ContactsExportBy-rulePost**](docs/ContactsAPI.md#contactsexportby-rulepost) | **Post** /contacts/export/by-rule | Export Contacts by Rule
*ContactsAPI* | [**ContactsExportByIdStatusGet**](docs/ContactsAPI.md#contactsexportbyidstatusget) | **Get** /contacts/export/{id}/status | Get Contact Export Status
*ContactsAPI* | [**ContactsExportPost**](docs/ContactsAPI.md#contactsexportpost) | **Post** /contacts/export | Export Contacts
*ContactsAPI* | [**ContactsGet**](docs/ContactsAPI.md#contactsget) | **Get** /contacts | List Contacts
*ContactsAPI* | [**ContactsImportFrom-urlPost**](docs/ContactsAPI.md#contactsimportfrom-urlpost) | **Post** /contacts/import/from-url | Import Contacts from URL
*ContactsAPI* | [**ContactsImportPost**](docs/ContactsAPI.md#contactsimportpost) | **Post** /contacts/import | Import Contacts
*ContactsAPI* | [**ContactsPost**](docs/ContactsAPI.md#contactspost) | **Post** /contacts | Add Contacts
*DomainsAPI* | [**DomainsByDomainDelete**](docs/DomainsAPI.md#domainsbydomaindelete) | **Delete** /domains/{domain} | Delete Domain
*DomainsAPI* | [**DomainsByDomainDkimPost**](docs/DomainsAPI.md#domainsbydomaindkimpost) | **Post** /domains/{domain}/dkim | Generate DKIM Keys
*DomainsAPI* | [**DomainsByDomainGet**](docs/DomainsAPI.md#domainsbydomainget) | **Get** /domains/{domain} | Load Domain
*DomainsAPI* | [**DomainsByDomainPut**](docs/DomainsAPI.md#domainsbydomainput) | **Put** /domains/{domain} | Update Domain
*DomainsAPI* | [**DomainsByDomainRestrictedGet**](docs/DomainsAPI.md#domainsbydomainrestrictedget) | **Get** /domains/{domain}/restricted | Check Domain Restriction
*DomainsAPI* | [**DomainsByDomainVerificationPut**](docs/DomainsAPI.md#domainsbydomainverificationput) | **Put** /domains/{domain}/verification | Verify Domain
*DomainsAPI* | [**DomainsByEmailDefaultPatch**](docs/DomainsAPI.md#domainsbyemaildefaultpatch) | **Patch** /domains/{email}/default | Set Default Sender
*DomainsAPI* | [**DomainsGet**](docs/DomainsAPI.md#domainsget) | **Get** /domains | List Domains
*DomainsAPI* | [**DomainsPost**](docs/DomainsAPI.md#domainspost) | **Post** /domains | Add Domain
*EmailsAPI* | [**EmailsByMessageidViewGet**](docs/EmailsAPI.md#emailsbymessageidviewget) | **Get** /emails/{messageId}/view | View Email
*EmailsAPI* | [**EmailsByTransactionidStatusGet**](docs/EmailsAPI.md#emailsbytransactionidstatusget) | **Get** /emails/{transactionId}/status | Get Send Status
*EmailsAPI* | [**EmailsMerge-filePost**](docs/EmailsAPI.md#emailsmerge-filepost) | **Post** /emails/merge-file | Send Email To A CSV File
*EmailsAPI* | [**EmailsPost**](docs/EmailsAPI.md#emailspost) | **Post** /emails | Send Bulk Email
*EmailsAPI* | [**EmailsTransactionalPost**](docs/EmailsAPI.md#emailstransactionalpost) | **Post** /emails/transactional | Send Transactional Email
*EmailsAPI* | [**EmailsTransactionalWith-attachmentsPost**](docs/EmailsAPI.md#emailstransactionalwith-attachmentspost) | **Post** /emails/transactional/with-attachments | Send Transactional Email With Attachments
*EmailsAPI* | [**EmailsWith-attachmentsPost**](docs/EmailsAPI.md#emailswith-attachmentspost) | **Post** /emails/with-attachments | Send Bulk Email With Attachments
*EventsAPI* | [**EventsByTransactionidGet**](docs/EventsAPI.md#eventsbytransactionidget) | **Get** /events/{transactionId} | List Transaction Events
*EventsAPI* | [**EventsChannelsByNameExportPost**](docs/EventsAPI.md#eventschannelsbynameexportpost) | **Post** /events/channels/{name}/export | Export Channel Events
*EventsAPI* | [**EventsChannelsByNameGet**](docs/EventsAPI.md#eventschannelsbynameget) | **Get** /events/channels/{name} | List Channel Events
*EventsAPI* | [**EventsChannelsExportByIdStatusGet**](docs/EventsAPI.md#eventschannelsexportbyidstatusget) | **Get** /events/channels/export/{id}/status | Get Channel Event Export Status
*EventsAPI* | [**EventsExportByIdStatusGet**](docs/EventsAPI.md#eventsexportbyidstatusget) | **Get** /events/export/{id}/status | Get Event Export Status
*EventsAPI* | [**EventsExportPost**](docs/EventsAPI.md#eventsexportpost) | **Post** /events/export | Export Events
*EventsAPI* | [**EventsGet**](docs/EventsAPI.md#eventsget) | **Get** /events | List Events
*EventsAPI* | [**EventsMessagesByMsgidGet**](docs/EventsAPI.md#eventsmessagesbymsgidget) | **Get** /events/messages/{msgid} | Load Message Event History
*FilesAPI* | [**FilesByNameDelete**](docs/FilesAPI.md#filesbynamedelete) | **Delete** /files/{name} | Delete File
*FilesAPI* | [**FilesByNameGet**](docs/FilesAPI.md#filesbynameget) | **Get** /files/{name} | Download File
*FilesAPI* | [**FilesByNameInfoGet**](docs/FilesAPI.md#filesbynameinfoget) | **Get** /files/{name}/info | Load File Details
*FilesAPI* | [**FilesGet**](docs/FilesAPI.md#filesget) | **Get** /files | List Files
*FilesAPI* | [**FilesPost**](docs/FilesAPI.md#filespost) | **Post** /files | Upload File
*InboundRoutesAPI* | [**InboundroutesByRouteidDelete**](docs/InboundRoutesAPI.md#inboundroutesbyrouteiddelete) | **Delete** /inbound-routes/{routeId} | Delete Inbound Route
*InboundRoutesAPI* | [**InboundroutesByRouteidGet**](docs/InboundRoutesAPI.md#inboundroutesbyrouteidget) | **Get** /inbound-routes/{routeId} | Load Inbound Route
*InboundRoutesAPI* | [**InboundroutesByRouteidPatch**](docs/InboundRoutesAPI.md#inboundroutesbyrouteidpatch) | **Patch** /inbound-routes/{routeId} | Update Inbound Route
*InboundRoutesAPI* | [**InboundroutesGet**](docs/InboundRoutesAPI.md#inboundroutesget) | **Get** /inbound-routes | List Inbound Routes
*InboundRoutesAPI* | [**InboundroutesOrderPut**](docs/InboundRoutesAPI.md#inboundroutesorderput) | **Put** /inbound-routes/order | Change Inbound Route Order
*InboundRoutesAPI* | [**InboundroutesPost**](docs/InboundRoutesAPI.md#inboundroutespost) | **Post** /inbound-routes | Add Inbound Route
*ListsAPI* | [**ListsByListnameContactsAllPost**](docs/ListsAPI.md#listsbylistnamecontactsallpost) | **Post** /lists/{listName}/contacts/all | Add All Contacts to List
*ListsAPI* | [**ListsByListnameContactsBy-rulePost**](docs/ListsAPI.md#listsbylistnamecontactsby-rulepost) | **Post** /lists/{listName}/contacts/by-rule | Add Contacts to List by Rule
*ListsAPI* | [**ListsByListnameContactsGet**](docs/ListsAPI.md#listsbylistnamecontactsget) | **Get** /lists/{listName}/contacts | List Contacts in List
*ListsAPI* | [**ListsByListnameContactsPost**](docs/ListsAPI.md#listsbylistnamecontactspost) | **Post** /lists/{listName}/contacts | Add Contacts to List
*ListsAPI* | [**ListsByListnameContactsRemoveAllPost**](docs/ListsAPI.md#listsbylistnamecontactsremoveallpost) | **Post** /lists/{listName}/contacts/remove/all | Remove All Contacts from List
*ListsAPI* | [**ListsByListnameContactsRemoveBy-rulePost**](docs/ListsAPI.md#listsbylistnamecontactsremoveby-rulepost) | **Post** /lists/{listName}/contacts/remove/by-rule | Remove Contacts from List by Rule
*ListsAPI* | [**ListsByListnameContactsRemovePost**](docs/ListsAPI.md#listsbylistnamecontactsremovepost) | **Post** /lists/{listName}/contacts/remove | Remove Contacts from List
*ListsAPI* | [**ListsByListnameDelete**](docs/ListsAPI.md#listsbylistnamedelete) | **Delete** /lists/{listName} | Delete List
*ListsAPI* | [**ListsByListnameGet**](docs/ListsAPI.md#listsbylistnameget) | **Get** /lists/{listName} | Get List
*ListsAPI* | [**ListsByListnamePatch**](docs/ListsAPI.md#listsbylistnamepatch) | **Patch** /lists/{listName} | Update List
*ListsAPI* | [**ListsGet**](docs/ListsAPI.md#listsget) | **Get** /lists | List Lists
*ListsAPI* | [**ListsPost**](docs/ListsAPI.md#listspost) | **Post** /lists | Add List
*SecurityAPI* | [**SecurityApikeysByNameDelete**](docs/SecurityAPI.md#securityapikeysbynamedelete) | **Delete** /security/apikeys/{name} | Delete API Key
*SecurityAPI* | [**SecurityApikeysByNameGet**](docs/SecurityAPI.md#securityapikeysbynameget) | **Get** /security/apikeys/{name} | Load API Key
*SecurityAPI* | [**SecurityApikeysByNamePatch**](docs/SecurityAPI.md#securityapikeysbynamepatch) | **Patch** /security/apikeys/{name} | Update API Key
*SecurityAPI* | [**SecurityApikeysGet**](docs/SecurityAPI.md#securityapikeysget) | **Get** /security/apikeys | List API Keys
*SecurityAPI* | [**SecurityApikeysPost**](docs/SecurityAPI.md#securityapikeyspost) | **Post** /security/apikeys | Add API Key
*SecurityAPI* | [**SecuritySmtpByNameDelete**](docs/SecurityAPI.md#securitysmtpbynamedelete) | **Delete** /security/smtp/{name} | Delete SMTP Credential
*SecurityAPI* | [**SecuritySmtpByNameGet**](docs/SecurityAPI.md#securitysmtpbynameget) | **Get** /security/smtp/{name} | Load SMTP Credential
*SecurityAPI* | [**SecuritySmtpByNamePatch**](docs/SecurityAPI.md#securitysmtpbynamepatch) | **Patch** /security/smtp/{name} | Update SMTP Credential
*SecurityAPI* | [**SecuritySmtpGet**](docs/SecurityAPI.md#securitysmtpget) | **Get** /security/smtp | List SMTP Credentials
*SecurityAPI* | [**SecuritySmtpPost**](docs/SecurityAPI.md#securitysmtppost) | **Post** /security/smtp | Add SMTP Credential
*SegmentsAPI* | [**SegmentsBySegmentnameDelete**](docs/SegmentsAPI.md#segmentsbysegmentnamedelete) | **Delete** /segments/{segmentName} | Delete Segment
*SegmentsAPI* | [**SegmentsBySegmentnameGet**](docs/SegmentsAPI.md#segmentsbysegmentnameget) | **Get** /segments/{segmentName} | Get Segment
*SegmentsAPI* | [**SegmentsBySegmentnamePatch**](docs/SegmentsAPI.md#segmentsbysegmentnamepatch) | **Patch** /segments/{segmentName} | Update Segment
*SegmentsAPI* | [**SegmentsGet**](docs/SegmentsAPI.md#segmentsget) | **Get** /segments | List Segments
*SegmentsAPI* | [**SegmentsPost**](docs/SegmentsAPI.md#segmentspost) | **Post** /segments | Add Segment
*StatisticsAPI* | [**StatisticsCampaignsByNameGet**](docs/StatisticsAPI.md#statisticscampaignsbynameget) | **Get** /statistics/campaigns/{name} | Load Campaign Statistics
*StatisticsAPI* | [**StatisticsCampaignsGet**](docs/StatisticsAPI.md#statisticscampaignsget) | **Get** /statistics/campaigns | List Campaign Statistics
*StatisticsAPI* | [**StatisticsChannelsByNameGet**](docs/StatisticsAPI.md#statisticschannelsbynameget) | **Get** /statistics/channels/{name} | Load Channel Statistics
*StatisticsAPI* | [**StatisticsChannelsGet**](docs/StatisticsAPI.md#statisticschannelsget) | **Get** /statistics/channels | List Channel Statistics
*StatisticsAPI* | [**StatisticsGet**](docs/StatisticsAPI.md#statisticsget) | **Get** /statistics | Load Account Statistics
*SubAccountsAPI* | [**SubaccountsByEmailCreditsPatch**](docs/SubAccountsAPI.md#subaccountsbyemailcreditspatch) | **Patch** /subaccounts/{email}/credits | Change Subaccount Credits
*SubAccountsAPI* | [**SubaccountsByEmailDelete**](docs/SubAccountsAPI.md#subaccountsbyemaildelete) | **Delete** /subaccounts/{email} | Request Subaccount Deletion
*SubAccountsAPI* | [**SubaccountsByEmailGet**](docs/SubAccountsAPI.md#subaccountsbyemailget) | **Get** /subaccounts/{email} | Load Subaccount
*SubAccountsAPI* | [**SubaccountsByEmailSettingsEmailPatch**](docs/SubAccountsAPI.md#subaccountsbyemailsettingsemailpatch) | **Patch** /subaccounts/{email}/settings/email | Update Subaccount Email Settings
*SubAccountsAPI* | [**SubaccountsGet**](docs/SubAccountsAPI.md#subaccountsget) | **Get** /subaccounts | List Subaccounts
*SubAccountsAPI* | [**SubaccountsPost**](docs/SubAccountsAPI.md#subaccountspost) | **Post** /subaccounts | Add Subaccount
*SuppressionsAPI* | [**SuppressionsBouncesGet**](docs/SuppressionsAPI.md#suppressionsbouncesget) | **Get** /suppressions/bounces | List Bounced Suppressions
*SuppressionsAPI* | [**SuppressionsBouncesImportPost**](docs/SuppressionsAPI.md#suppressionsbouncesimportpost) | **Post** /suppressions/bounces/import | Import Bounced Suppressions
*SuppressionsAPI* | [**SuppressionsBouncesPost**](docs/SuppressionsAPI.md#suppressionsbouncespost) | **Post** /suppressions/bounces | Add Bounced Suppressions
*SuppressionsAPI* | [**SuppressionsByEmailDelete**](docs/SuppressionsAPI.md#suppressionsbyemaildelete) | **Delete** /suppressions/{email} | Delete Suppression
*SuppressionsAPI* | [**SuppressionsByEmailGet**](docs/SuppressionsAPI.md#suppressionsbyemailget) | **Get** /suppressions/{email} | Get Suppression
*SuppressionsAPI* | [**SuppressionsComplaintsGet**](docs/SuppressionsAPI.md#suppressionscomplaintsget) | **Get** /suppressions/complaints | List Complaint Suppressions
*SuppressionsAPI* | [**SuppressionsComplaintsImportPost**](docs/SuppressionsAPI.md#suppressionscomplaintsimportpost) | **Post** /suppressions/complaints/import | Import Complaint Suppressions
*SuppressionsAPI* | [**SuppressionsComplaintsPost**](docs/SuppressionsAPI.md#suppressionscomplaintspost) | **Post** /suppressions/complaints | Add Complaint Suppressions
*SuppressionsAPI* | [**SuppressionsGet**](docs/SuppressionsAPI.md#suppressionsget) | **Get** /suppressions | List Suppressions
*SuppressionsAPI* | [**SuppressionsPost**](docs/SuppressionsAPI.md#suppressionspost) | **Post** /suppressions | Add Suppressions
*SuppressionsAPI* | [**SuppressionsUnsubscribesGet**](docs/SuppressionsAPI.md#suppressionsunsubscribesget) | **Get** /suppressions/unsubscribes | List Unsubscribed Suppressions
*SuppressionsAPI* | [**SuppressionsUnsubscribesImportPost**](docs/SuppressionsAPI.md#suppressionsunsubscribesimportpost) | **Post** /suppressions/unsubscribes/import | Import Unsubscribed Suppressions
*SuppressionsAPI* | [**SuppressionsUnsubscribesPost**](docs/SuppressionsAPI.md#suppressionsunsubscribespost) | **Post** /suppressions/unsubscribes | Add Unsubscribed Suppressions
*TemplatesAPI* | [**TemplatesByTemplatenameDelete**](docs/TemplatesAPI.md#templatesbytemplatenamedelete) | **Delete** /templates/{templateName} | Delete Template
*TemplatesAPI* | [**TemplatesByTemplatenameGet**](docs/TemplatesAPI.md#templatesbytemplatenameget) | **Get** /templates/{templateName} | Get Template
*TemplatesAPI* | [**TemplatesByTemplatenamePut**](docs/TemplatesAPI.md#templatesbytemplatenameput) | **Put** /templates/{templateName} | Update Template
*TemplatesAPI* | [**TemplatesCategoriesListGet**](docs/TemplatesAPI.md#templatescategorieslistget) | **Get** /templates/categories/list | List Templates by Category
*TemplatesAPI* | [**TemplatesGet**](docs/TemplatesAPI.md#templatesget) | **Get** /templates | List Templates
*TemplatesAPI* | [**TemplatesPost**](docs/TemplatesAPI.md#templatespost) | **Post** /templates | Add Template
*VerificationsAPI* | [**VerificationsByEmailDelete**](docs/VerificationsAPI.md#verificationsbyemaildelete) | **Delete** /verifications/{email} | Delete Email Verification
*VerificationsAPI* | [**VerificationsByEmailGet**](docs/VerificationsAPI.md#verificationsbyemailget) | **Get** /verifications/{email} | Get Email Verification
*VerificationsAPI* | [**VerificationsByEmailPost**](docs/VerificationsAPI.md#verificationsbyemailpost) | **Post** /verifications/{email} | Verify Email
*VerificationsAPI* | [**VerificationsFilesByIdDelete**](docs/VerificationsAPI.md#verificationsfilesbyiddelete) | **Delete** /verifications/files/{id} | Delete Verification File
*VerificationsAPI* | [**VerificationsFilesByIdDownloadGet**](docs/VerificationsAPI.md#verificationsfilesbyiddownloadget) | **Get** /verifications/files/{id}/download | Get Verification File Download
*VerificationsAPI* | [**VerificationsFilesByIdGet**](docs/VerificationsAPI.md#verificationsfilesbyidget) | **Get** /verifications/files/{id} | Get Verification File
*VerificationsAPI* | [**VerificationsFilesByIdResultsGet**](docs/VerificationsAPI.md#verificationsfilesbyidresultsget) | **Get** /verifications/files/{id}/results | List Verification File Results
*VerificationsAPI* | [**VerificationsFilesByIdStartPost**](docs/VerificationsAPI.md#verificationsfilesbyidstartpost) | **Post** /verifications/files/{id}/start | Start Verification File
*VerificationsAPI* | [**VerificationsFilesGet**](docs/VerificationsAPI.md#verificationsfilesget) | **Get** /verifications/files | List Verification Files
*VerificationsAPI* | [**VerificationsFilesPost**](docs/VerificationsAPI.md#verificationsfilespost) | **Post** /verifications/files | Upload Verification File
*VerificationsAPI* | [**VerificationsGet**](docs/VerificationsAPI.md#verificationsget) | **Get** /verifications | List Email Verifications
*WebhooksAPI* | [**WebhooksByWebhookidDelete**](docs/WebhooksAPI.md#webhooksbywebhookiddelete) | **Delete** /webhooks/{webhookId} | Delete Webhook
*WebhooksAPI* | [**WebhooksByWebhookidGet**](docs/WebhooksAPI.md#webhooksbywebhookidget) | **Get** /webhooks/{webhookId} | Load Webhook
*WebhooksAPI* | [**WebhooksByWebhookidPatch**](docs/WebhooksAPI.md#webhooksbywebhookidpatch) | **Patch** /webhooks/{webhookId} | Update Webhook
*WebhooksAPI* | [**WebhooksByWebhookidSecretRotatePost**](docs/WebhooksAPI.md#webhooksbywebhookidsecretrotatepost) | **Post** /webhooks/{webhookId}/secret/rotate | Rotate Webhook Signing Secret
*WebhooksAPI* | [**WebhooksGet**](docs/WebhooksAPI.md#webhooksget) | **Get** /webhooks | List Webhooks
*WebhooksAPI* | [**WebhooksPost**](docs/WebhooksAPI.md#webhookspost) | **Post** /webhooks | Add Webhook


</details>
<!-- END GENERATED:api-reference -->

## Models

<!-- BEGIN GENERATED:models -->
<details>
<summary><strong>Show all 221 models</strong></summary>


 - [AccessLevel](docs/AccessLevel.md)
 - [Api5Actor](docs/Api5Actor.md)
 - [Api5AgentNote](docs/Api5AgentNote.md)
 - [Api5Blocker](docs/Api5Blocker.md)
 - [Api5DnsRecord](docs/Api5DnsRecord.md)
 - [Api5Envelope](docs/Api5Envelope.md)
 - [Api5Meta](docs/Api5Meta.md)
 - [Api5NextStep](docs/Api5NextStep.md)
 - [Api5Operation](docs/Api5Operation.md)
 - [Api5Page](docs/Api5Page.md)
 - [Api5Poll](docs/Api5Poll.md)
 - [Api5Problem](docs/Api5Problem.md)
 - [Api5RequestBody](docs/Api5RequestBody.md)
 - [Api5RequestPart](docs/Api5RequestPart.md)
 - [Api5State](docs/Api5State.md)
 - [ApiKeyChanges](docs/ApiKeyChanges.md)
 - [ApiKeyDetails](docs/ApiKeyDetails.md)
 - [ApiKeyDetailsApi5Envelope](docs/ApiKeyDetailsApi5Envelope.md)
 - [ApiKeyDetailsListApi5Envelope](docs/ApiKeyDetailsListApi5Envelope.md)
 - [ApiKeyPreset](docs/ApiKeyPreset.md)
 - [ApiKeyToAdd](docs/ApiKeyToAdd.md)
 - [BulkEmail](docs/BulkEmail.md)
 - [BulkEmailRecipient](docs/BulkEmailRecipient.md)
 - [CampaignContent](docs/CampaignContent.md)
 - [CampaignDeliveryOptimization](docs/CampaignDeliveryOptimization.md)
 - [CampaignDetails](docs/CampaignDetails.md)
 - [CampaignDetailsApi5Envelope](docs/CampaignDetailsApi5Envelope.md)
 - [CampaignDetailsListApi5Envelope](docs/CampaignDetailsListApi5Envelope.md)
 - [CampaignOptions](docs/CampaignOptions.md)
 - [CampaignRecipients](docs/CampaignRecipients.md)
 - [CampaignSplitOptimization](docs/CampaignSplitOptimization.md)
 - [CampaignSplitOptions](docs/CampaignSplitOptions.md)
 - [CampaignStatus](docs/CampaignStatus.md)
 - [CampaignToSave](docs/CampaignToSave.md)
 - [CampaignUtm](docs/CampaignUtm.md)
 - [ChannelStatisticsSummary](docs/ChannelStatisticsSummary.md)
 - [ChannelStatisticsSummaryApi5Envelope](docs/ChannelStatisticsSummaryApi5Envelope.md)
 - [ChannelStatisticsSummaryListApi5Envelope](docs/ChannelStatisticsSummaryListApi5Envelope.md)
 - [ConsentTracking](docs/ConsentTracking.md)
 - [ContactActivity](docs/ContactActivity.md)
 - [ContactAddOutcome](docs/ContactAddOutcome.md)
 - [ContactAddition](docs/ContactAddition.md)
 - [ContactAdditions](docs/ContactAdditions.md)
 - [ContactAdditionsApi5Envelope](docs/ContactAdditionsApi5Envelope.md)
 - [ContactChanges](docs/ContactChanges.md)
 - [ContactConsent](docs/ContactConsent.md)
 - [ContactCustomField](docs/ContactCustomField.md)
 - [ContactDeleteOutcome](docs/ContactDeleteOutcome.md)
 - [ContactDeletion](docs/ContactDeletion.md)
 - [ContactDeletions](docs/ContactDeletions.md)
 - [ContactDeletionsApi5Envelope](docs/ContactDeletionsApi5Envelope.md)
 - [ContactDetails](docs/ContactDetails.md)
 - [ContactDetailsApi5Envelope](docs/ContactDetailsApi5Envelope.md)
 - [ContactDetailsListApi5Envelope](docs/ContactDetailsListApi5Envelope.md)
 - [ContactExport](docs/ContactExport.md)
 - [ContactExportApi5Envelope](docs/ContactExportApi5Envelope.md)
 - [ContactExportCompressionFormat](docs/ContactExportCompressionFormat.md)
 - [ContactExportFileFormat](docs/ContactExportFileFormat.md)
 - [ContactExportStatus](docs/ContactExportStatus.md)
 - [ContactExportStatusApi5Envelope](docs/ContactExportStatusApi5Envelope.md)
 - [ContactHistoryEvent](docs/ContactHistoryEvent.md)
 - [ContactHistoryEventListApi5Envelope](docs/ContactHistoryEventListApi5Envelope.md)
 - [ContactHistoryEventType](docs/ContactHistoryEventType.md)
 - [ContactImport](docs/ContactImport.md)
 - [ContactImportApi5Envelope](docs/ContactImportApi5Envelope.md)
 - [ContactImportFromUrl](docs/ContactImportFromUrl.md)
 - [ContactSelectionByEmails](docs/ContactSelectionByEmails.md)
 - [ContactSelectionByRule](docs/ContactSelectionByRule.md)
 - [ContactSource](docs/ContactSource.md)
 - [ContactStatus](docs/ContactStatus.md)
 - [ContactToAdd](docs/ContactToAdd.md)
 - [ContactsDeleted](docs/ContactsDeleted.md)
 - [ContactsDeletedApi5Envelope](docs/ContactsDeletedApi5Envelope.md)
 - [ContactsToAdd](docs/ContactsToAdd.md)
 - [CreditChange](docs/CreditChange.md)
 - [DomainBounces](docs/DomainBounces.md)
 - [DomainCertificate](docs/DomainCertificate.md)
 - [DomainCertificateStatus](docs/DomainCertificateStatus.md)
 - [DomainDetails](docs/DomainDetails.md)
 - [DomainDetailsApi5Envelope](docs/DomainDetailsApi5Envelope.md)
 - [DomainDetailsListApi5Envelope](docs/DomainDetailsListApi5Envelope.md)
 - [DomainDkimRecord](docs/DomainDkimRecord.md)
 - [DomainDkimRecordApi5Envelope](docs/DomainDkimRecordApi5Envelope.md)
 - [DomainDnsChecks](docs/DomainDnsChecks.md)
 - [DomainRestriction](docs/DomainRestriction.md)
 - [DomainRestrictionApi5Envelope](docs/DomainRestrictionApi5Envelope.md)
 - [DomainToAdd](docs/DomainToAdd.md)
 - [DomainToUpdate](docs/DomainToUpdate.md)
 - [DomainTracking](docs/DomainTracking.md)
 - [DomainTrackingStatus](docs/DomainTrackingStatus.md)
 - [DomainTrackingType](docs/DomainTrackingType.md)
 - [EmailBodyPart](docs/EmailBodyPart.md)
 - [EmailBodyType](docs/EmailBodyType.md)
 - [EmailContent](docs/EmailContent.md)
 - [EmailEncoding](docs/EmailEncoding.md)
 - [EmailFailureReason](docs/EmailFailureReason.md)
 - [EmailHeader](docs/EmailHeader.md)
 - [EmailMergeField](docs/EmailMergeField.md)
 - [EmailMessage](docs/EmailMessage.md)
 - [EmailMessageApi5Envelope](docs/EmailMessageApi5Envelope.md)
 - [EmailMessageAttachment](docs/EmailMessageAttachment.md)
 - [EmailMessageStatus](docs/EmailMessageStatus.md)
 - [EmailOptions](docs/EmailOptions.md)
 - [EmailPredictedVerificationStatus](docs/EmailPredictedVerificationStatus.md)
 - [EmailRecipientFailure](docs/EmailRecipientFailure.md)
 - [EmailSendResult](docs/EmailSendResult.md)
 - [EmailSendResultApi5Envelope](docs/EmailSendResultApi5Envelope.md)
 - [EmailSettings](docs/EmailSettings.md)
 - [EmailSettingsChanges](docs/EmailSettingsChanges.md)
 - [EmailTransactionProgress](docs/EmailTransactionProgress.md)
 - [EmailTransactionRecipients](docs/EmailTransactionRecipients.md)
 - [EmailTransactionStatus](docs/EmailTransactionStatus.md)
 - [EmailTransactionStatusApi5Envelope](docs/EmailTransactionStatusApi5Envelope.md)
 - [EmailUtm](docs/EmailUtm.md)
 - [EmailVerification](docs/EmailVerification.md)
 - [EmailVerificationApi5Envelope](docs/EmailVerificationApi5Envelope.md)
 - [EmailVerificationListApi5Envelope](docs/EmailVerificationListApi5Envelope.md)
 - [EmailVerificationStatus](docs/EmailVerificationStatus.md)
 - [EmailsToSuppress](docs/EmailsToSuppress.md)
 - [EventDetails](docs/EventDetails.md)
 - [EventDetailsListApi5Envelope](docs/EventDetailsListApi5Envelope.md)
 - [EventExport](docs/EventExport.md)
 - [EventExportApi5Envelope](docs/EventExportApi5Envelope.md)
 - [EventExportCompressionFormat](docs/EventExportCompressionFormat.md)
 - [EventExportFileFormat](docs/EventExportFileFormat.md)
 - [EventExportStatus](docs/EventExportStatus.md)
 - [EventExportStatusApi5Envelope](docs/EventExportStatusApi5Envelope.md)
 - [EventHorizon](docs/EventHorizon.md)
 - [EventMessageCategory](docs/EventMessageCategory.md)
 - [EventOrderBy](docs/EventOrderBy.md)
 - [EventType](docs/EventType.md)
 - [InboundAction](docs/InboundAction.md)
 - [InboundFilterType](docs/InboundFilterType.md)
 - [InboundRouteChanges](docs/InboundRouteChanges.md)
 - [InboundRouteDetails](docs/InboundRouteDetails.md)
 - [InboundRouteDetailsApi5Envelope](docs/InboundRouteDetailsApi5Envelope.md)
 - [InboundRouteDetailsListApi5Envelope](docs/InboundRouteDetailsListApi5Envelope.md)
 - [InboundRouteOrder](docs/InboundRouteOrder.md)
 - [InboundRouteToAdd](docs/InboundRouteToAdd.md)
 - [ListChanges](docs/ListChanges.md)
 - [ListContactChange](docs/ListContactChange.md)
 - [ListContactChanges](docs/ListContactChanges.md)
 - [ListContactChangesApi5Envelope](docs/ListContactChangesApi5Envelope.md)
 - [ListContactEmails](docs/ListContactEmails.md)
 - [ListContactOutcome](docs/ListContactOutcome.md)
 - [ListContactRule](docs/ListContactRule.md)
 - [ListDetails](docs/ListDetails.md)
 - [ListDetailsApi5Envelope](docs/ListDetailsApi5Envelope.md)
 - [ListDetailsListApi5Envelope](docs/ListDetailsListApi5Envelope.md)
 - [ListToAdd](docs/ListToAdd.md)
 - [ListedTemplateScope](docs/ListedTemplateScope.md)
 - [MergeFileEmail](docs/MergeFileEmail.md)
 - [MessageEvent](docs/MessageEvent.md)
 - [MessageEventHistory](docs/MessageEventHistory.md)
 - [MessageEventHistoryApi5Envelope](docs/MessageEventHistoryApi5Envelope.md)
 - [NewApiKey](docs/NewApiKey.md)
 - [NewApiKeyApi5Envelope](docs/NewApiKeyApi5Envelope.md)
 - [NewSmtpCredential](docs/NewSmtpCredential.md)
 - [NewSmtpCredentialApi5Envelope](docs/NewSmtpCredentialApi5Envelope.md)
 - [SegmentChanges](docs/SegmentChanges.md)
 - [SegmentDetails](docs/SegmentDetails.md)
 - [SegmentDetailsApi5Envelope](docs/SegmentDetailsApi5Envelope.md)
 - [SegmentDetailsListApi5Envelope](docs/SegmentDetailsListApi5Envelope.md)
 - [SegmentToAdd](docs/SegmentToAdd.md)
 - [SmtpCredentialChanges](docs/SmtpCredentialChanges.md)
 - [SmtpCredentialDetails](docs/SmtpCredentialDetails.md)
 - [SmtpCredentialDetailsApi5Envelope](docs/SmtpCredentialDetailsApi5Envelope.md)
 - [SmtpCredentialDetailsListApi5Envelope](docs/SmtpCredentialDetailsListApi5Envelope.md)
 - [SmtpCredentialToAdd](docs/SmtpCredentialToAdd.md)
 - [StatisticsSummary](docs/StatisticsSummary.md)
 - [StatisticsSummaryApi5Envelope](docs/StatisticsSummaryApi5Envelope.md)
 - [StoredFile](docs/StoredFile.md)
 - [StoredFileApi5Envelope](docs/StoredFileApi5Envelope.md)
 - [StoredFileListApi5Envelope](docs/StoredFileListApi5Envelope.md)
 - [SubaccountCreated](docs/SubaccountCreated.md)
 - [SubaccountCreatedApi5Envelope](docs/SubaccountCreatedApi5Envelope.md)
 - [SubaccountDetails](docs/SubaccountDetails.md)
 - [SubaccountDetailsApi5Envelope](docs/SubaccountDetailsApi5Envelope.md)
 - [SubaccountDetailsListApi5Envelope](docs/SubaccountDetailsListApi5Envelope.md)
 - [SubaccountStatus](docs/SubaccountStatus.md)
 - [SubaccountToAdd](docs/SubaccountToAdd.md)
 - [Suppression](docs/Suppression.md)
 - [SuppressionApi5Envelope](docs/SuppressionApi5Envelope.md)
 - [SuppressionImport](docs/SuppressionImport.md)
 - [SuppressionImportApi5Envelope](docs/SuppressionImportApi5Envelope.md)
 - [SuppressionListApi5Envelope](docs/SuppressionListApi5Envelope.md)
 - [SuppressionType](docs/SuppressionType.md)
 - [SuppressionsAdded](docs/SuppressionsAdded.md)
 - [SuppressionsAddedApi5Envelope](docs/SuppressionsAddedApi5Envelope.md)
 - [SuppressionsToAdd](docs/SuppressionsToAdd.md)
 - [TemplateBodyPart](docs/TemplateBodyPart.md)
 - [TemplateBodyType](docs/TemplateBodyType.md)
 - [TemplateCategoryItem](docs/TemplateCategoryItem.md)
 - [TemplateCategoryItemListApi5Envelope](docs/TemplateCategoryItemListApi5Envelope.md)
 - [TemplateDetails](docs/TemplateDetails.md)
 - [TemplateDetailsApi5Envelope](docs/TemplateDetailsApi5Envelope.md)
 - [TemplateDetailsListApi5Envelope](docs/TemplateDetailsListApi5Envelope.md)
 - [TemplateListCategory](docs/TemplateListCategory.md)
 - [TemplateScope](docs/TemplateScope.md)
 - [TemplateToSave](docs/TemplateToSave.md)
 - [TemplateType](docs/TemplateType.md)
 - [TransactionalEmail](docs/TransactionalEmail.md)
 - [TransactionalEmailRecipients](docs/TransactionalEmailRecipients.md)
 - [VerificationFile](docs/VerificationFile.md)
 - [VerificationFileApi5Envelope](docs/VerificationFileApi5Envelope.md)
 - [VerificationFileDownload](docs/VerificationFileDownload.md)
 - [VerificationFileDownloadApi5Envelope](docs/VerificationFileDownloadApi5Envelope.md)
 - [VerificationFileListApi5Envelope](docs/VerificationFileListApi5Envelope.md)
 - [VerificationFileStart](docs/VerificationFileStart.md)
 - [VerificationFileStartApi5Envelope](docs/VerificationFileStartApi5Envelope.md)
 - [VerificationFileState](docs/VerificationFileState.md)
 - [VerificationFileUpload](docs/VerificationFileUpload.md)
 - [WebhookChanges](docs/WebhookChanges.md)
 - [WebhookDelivery](docs/WebhookDelivery.md)
 - [WebhookDetails](docs/WebhookDetails.md)
 - [WebhookDetailsApi5Envelope](docs/WebhookDetailsApi5Envelope.md)
 - [WebhookDetailsListApi5Envelope](docs/WebhookDetailsListApi5Envelope.md)
 - [WebhookEventChanges](docs/WebhookEventChanges.md)
 - [WebhookEvents](docs/WebhookEvents.md)
 - [WebhookEventsToAdd](docs/WebhookEventsToAdd.md)
 - [WebhookToAdd](docs/WebhookToAdd.md)


</details>
<!-- END GENERATED:models -->

## Versioning

<!-- BEGIN GENERATED:versioning -->
The SDK follows the Elastic Email API v5 and uses [semantic import versioning](https://go.dev/blog/v2-go-modules), so the major version is part of the module path (`/v5`). Available versions are listed on [pkg.go.dev](https://pkg.go.dev/github.com/elasticemail/elasticemail-go/v5?tab=versions) and in [GitHub Releases](https://github.com/ElasticEmail/elasticemail-go/releases).

<details>
<summary>Build details</summary>

- API version: 5.0.0
- SDK version: 5.0.0
- Generator version: 7.27.0
- Build package: `org.openapitools.codegen.languages.GoClientCodegen`

</details>
<!-- END GENERATED:versioning -->

## Contributing

<!-- BEGIN GENERATED:contributing -->
Contributions are welcome! Most of this SDK is generated from the Elastic Email OpenAPI specification, so please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

- 🐛 [Report a bug](https://github.com/ElasticEmail/elasticemail-go/issues/new?template=bug_report.md)
- 💡 [Request a feature](https://github.com/ElasticEmail/elasticemail-go/issues/new?template=feature_request.md)
- 🔒 [Report a security issue](SECURITY.md)

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md).
<!-- END GENERATED:contributing -->

## Support

<!-- BEGIN GENERATED:support -->
> [!IMPORTANT]
> The fastest way to get help is the **chat widget on [elasticemail.com](https://elasticemail.com)**. Our support team can help with your account, sending, deliverability and API questions.

- 💬 [Chat with support on elasticemail.com](https://elasticemail.com) (preferred)
- 📚 [API documentation](https://docs.elasticemail.com/docs/api-reference/v5)
- 🧪 [Examples repository](https://github.com/ElasticEmail/elasticemail-examples)
- 🐛 [GitHub issues](https://github.com/ElasticEmail/elasticemail-go/issues), for bugs in this SDK only
<!-- END GENERATED:support -->

## License

<!-- BEGIN GENERATED:license -->
Released under the [MIT License](LICENSE). Copyright © 2021–2026 Elastic Email.
<!-- END GENERATED:license -->
