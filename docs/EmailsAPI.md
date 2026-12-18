# \EmailsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**EmailsByMessageidViewGet**](EmailsAPI.md#EmailsByMessageidViewGet) | **Get** /emails/{messageId}/view | View Email
[**EmailsByTransactionidStatusGet**](EmailsAPI.md#EmailsByTransactionidStatusGet) | **Get** /emails/{transactionId}/status | Get Send Status
[**EmailsMergeFilePost**](EmailsAPI.md#EmailsMergeFilePost) | **Post** /emails/merge-file | Send Email To A CSV File
[**EmailsPost**](EmailsAPI.md#EmailsPost) | **Post** /emails | Send Bulk Email
[**EmailsTransactionalPost**](EmailsAPI.md#EmailsTransactionalPost) | **Post** /emails/transactional | Send Transactional Email
[**EmailsTransactionalWithAttachmentsPost**](EmailsAPI.md#EmailsTransactionalWithAttachmentsPost) | **Post** /emails/transactional/with-attachments | Send Transactional Email With Attachments
[**EmailsWithAttachmentsPost**](EmailsAPI.md#EmailsWithAttachmentsPost) | **Post** /emails/with-attachments | Send Bulk Email With Attachments



## EmailsByMessageidViewGet

> EmailMessageApi5Envelope EmailsByMessageidViewGet(ctx, messageId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

View Email



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	messageId := "messageId_example" // string | The email's message id, as a single-recipient send or the status operation returns it.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsByMessageidViewGet(context.Background(), messageId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsByMessageidViewGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsByMessageidViewGet`: EmailMessageApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsByMessageidViewGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**messageId** | **string** | The email&#39;s message id, as a single-recipient send or the status operation returns it. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEmailsByMessageidViewGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailMessageApi5Envelope**](EmailMessageApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsByTransactionidStatusGet

> EmailTransactionStatusApi5Envelope EmailsByTransactionidStatusGet(ctx, transactionId).IncludeRecipients(includeRecipients).IncludeMessageIds(includeMessageIds).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Send Status



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	transactionId := "transactionId_example" // string | The TransactionId the send returned.
	includeRecipients := true // bool | Whether to list the addresses behind each count. (optional) (default to false)
	includeMessageIds := true // bool | Whether to list the message id of every email in the send. (optional) (default to false)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsByTransactionidStatusGet(context.Background(), transactionId).IncludeRecipients(includeRecipients).IncludeMessageIds(includeMessageIds).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsByTransactionidStatusGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsByTransactionidStatusGet`: EmailTransactionStatusApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsByTransactionidStatusGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transactionId** | **string** | The TransactionId the send returned. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEmailsByTransactionidStatusGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **includeRecipients** | **bool** | Whether to list the addresses behind each count. | [default to false]
 **includeMessageIds** | **bool** | Whether to list the message id of every email in the send. | [default to false]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailTransactionStatusApi5Envelope**](EmailTransactionStatusApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsMergeFilePost

> EmailSendResultApi5Envelope EmailsMergeFilePost(ctx).Message(message).Files(files).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Send Email To A CSV File



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	message := *openapiclient.NewMergeFileEmail("MergeFileName_example", *openapiclient.NewEmailContent()) // MergeFileEmail | 
	files := []*os.File{"TODO"} // []*os.File | The CSV of recipients, then any files to attach, one part per file, each with a file name.
	idempotencyKey := "6f1c2a7e-3b4d-4e8f-9a1b-2c3d4e5f6a7b" // string | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsMergeFilePost(context.Background()).Message(message).Files(files).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsMergeFilePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsMergeFilePost`: EmailSendResultApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsMergeFilePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEmailsMergeFilePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **message** | [**MergeFileEmail**](MergeFileEmail.md) |  | 
 **files** | **[]*os.File** | The CSV of recipients, then any files to attach, one part per file, each with a file name. | 
 **idempotencyKey** | **string** | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailSendResultApi5Envelope**](EmailSendResultApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsPost

> EmailSendResultApi5Envelope EmailsPost(ctx).BulkEmail(bulkEmail).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Send Bulk Email



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	bulkEmail := *openapiclient.NewBulkEmail([]openapiclient.BulkEmailRecipient{*openapiclient.NewBulkEmailRecipient("Email_example")}, *openapiclient.NewEmailContent()) // BulkEmail | The email to send.
	idempotencyKey := "6f1c2a7e-3b4d-4e8f-9a1b-2c3d4e5f6a7b" // string | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsPost(context.Background()).BulkEmail(bulkEmail).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsPost`: EmailSendResultApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEmailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **bulkEmail** | [**BulkEmail**](BulkEmail.md) | The email to send. | 
 **idempotencyKey** | **string** | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailSendResultApi5Envelope**](EmailSendResultApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsTransactionalPost

> EmailSendResultApi5Envelope EmailsTransactionalPost(ctx).TransactionalEmail(transactionalEmail).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Send Transactional Email



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	transactionalEmail := *openapiclient.NewTransactionalEmail(*openapiclient.NewTransactionalEmailRecipients([]string{"To_example"}), *openapiclient.NewEmailContent()) // TransactionalEmail | The email to send.
	idempotencyKey := "6f1c2a7e-3b4d-4e8f-9a1b-2c3d4e5f6a7b" // string | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsTransactionalPost(context.Background()).TransactionalEmail(transactionalEmail).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsTransactionalPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsTransactionalPost`: EmailSendResultApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsTransactionalPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEmailsTransactionalPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **transactionalEmail** | [**TransactionalEmail**](TransactionalEmail.md) | The email to send. | 
 **idempotencyKey** | **string** | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailSendResultApi5Envelope**](EmailSendResultApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsTransactionalWithAttachmentsPost

> EmailSendResultApi5Envelope EmailsTransactionalWithAttachmentsPost(ctx).Message(message).Attachments(attachments).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Send Transactional Email With Attachments



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	message := *openapiclient.NewTransactionalEmail(*openapiclient.NewTransactionalEmailRecipients([]string{"To_example"}), *openapiclient.NewEmailContent()) // TransactionalEmail | 
	attachments := []*os.File{"TODO"} // []*os.File | The files to attach, one part per file, each with a file name.
	idempotencyKey := "6f1c2a7e-3b4d-4e8f-9a1b-2c3d4e5f6a7b" // string | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsTransactionalWithAttachmentsPost(context.Background()).Message(message).Attachments(attachments).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsTransactionalWithAttachmentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsTransactionalWithAttachmentsPost`: EmailSendResultApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsTransactionalWithAttachmentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEmailsTransactionalWithAttachmentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **message** | [**TransactionalEmail**](TransactionalEmail.md) |  | 
 **attachments** | **[]*os.File** | The files to attach, one part per file, each with a file name. | 
 **idempotencyKey** | **string** | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailSendResultApi5Envelope**](EmailSendResultApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EmailsWithAttachmentsPost

> EmailSendResultApi5Envelope EmailsWithAttachmentsPost(ctx).Message(message).Attachments(attachments).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Send Bulk Email With Attachments



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	message := *openapiclient.NewBulkEmail([]openapiclient.BulkEmailRecipient{*openapiclient.NewBulkEmailRecipient("Email_example")}, *openapiclient.NewEmailContent()) // BulkEmail | 
	attachments := []*os.File{"TODO"} // []*os.File | The files to attach, one part per file, each with a file name.
	idempotencyKey := "6f1c2a7e-3b4d-4e8f-9a1b-2c3d4e5f6a7b" // string | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EmailsAPI.EmailsWithAttachmentsPost(context.Background()).Message(message).Attachments(attachments).IdempotencyKey(idempotencyKey).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EmailsAPI.EmailsWithAttachmentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EmailsWithAttachmentsPost`: EmailSendResultApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EmailsAPI.EmailsWithAttachmentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEmailsWithAttachmentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **message** | [**BulkEmail**](BulkEmail.md) |  | 
 **attachments** | **[]*os.File** | The files to attach, one part per file, each with a file name. | 
 **idempotencyKey** | **string** | Makes a retry of this request safe. A repeated request with the same key and the same body gets the stored response of the first one and is not executed again. Generate a new key, e.g. a UUID v4, for each request and reuse it only to retry that request. Keys are scoped to the account and kept for 24 hours after the first request. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EmailSendResultApi5Envelope**](EmailSendResultApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

