# \ContactsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ContactsByEmailDelete**](ContactsAPI.md#ContactsByEmailDelete) | **Delete** /contacts/{email} | Delete Contact
[**ContactsByEmailGet**](ContactsAPI.md#ContactsByEmailGet) | **Get** /contacts/{email} | Get Contact
[**ContactsByEmailHistoryGet**](ContactsAPI.md#ContactsByEmailHistoryGet) | **Get** /contacts/{email}/history | Load Contact History
[**ContactsByEmailPatch**](ContactsAPI.md#ContactsByEmailPatch) | **Patch** /contacts/{email} | Update Contact
[**ContactsDeleteByRulePost**](ContactsAPI.md#ContactsDeleteByRulePost) | **Post** /contacts/delete/by-rule | Delete Contacts by Rule
[**ContactsDeletePost**](ContactsAPI.md#ContactsDeletePost) | **Post** /contacts/delete | Delete Contacts
[**ContactsExportAllPost**](ContactsAPI.md#ContactsExportAllPost) | **Post** /contacts/export/all | Export All Contacts
[**ContactsExportByIdStatusGet**](ContactsAPI.md#ContactsExportByIdStatusGet) | **Get** /contacts/export/{id}/status | Get Contact Export Status
[**ContactsExportByRulePost**](ContactsAPI.md#ContactsExportByRulePost) | **Post** /contacts/export/by-rule | Export Contacts by Rule
[**ContactsExportPost**](ContactsAPI.md#ContactsExportPost) | **Post** /contacts/export | Export Contacts
[**ContactsGet**](ContactsAPI.md#ContactsGet) | **Get** /contacts | List Contacts
[**ContactsImportFromUrlPost**](ContactsAPI.md#ContactsImportFromUrlPost) | **Post** /contacts/import/from-url | Import Contacts from URL
[**ContactsImportPost**](ContactsAPI.md#ContactsImportPost) | **Post** /contacts/import | Import Contacts
[**ContactsPost**](ContactsAPI.md#ContactsPost) | **Post** /contacts | Add Contacts



## ContactsByEmailDelete

> ContactDetailsApi5Envelope ContactsByEmailDelete(ctx, email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Contact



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
	email := "email_example" // string | The contact's email address.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsByEmailDelete(context.Background(), email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsByEmailDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsByEmailDelete`: ContactDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsByEmailDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | The contact&#39;s email address. | 

### Other Parameters

Other parameters are passed through a pointer to a apiContactsByEmailDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactDetailsApi5Envelope**](ContactDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsByEmailGet

> ContactDetailsApi5Envelope ContactsByEmailGet(ctx, email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Contact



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
	email := "email_example" // string | The contact's email address.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsByEmailGet(context.Background(), email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsByEmailGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsByEmailGet`: ContactDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsByEmailGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | The contact&#39;s email address. | 

### Other Parameters

Other parameters are passed through a pointer to a apiContactsByEmailGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactDetailsApi5Envelope**](ContactDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsByEmailHistoryGet

> ContactHistoryEventListApi5Envelope ContactsByEmailHistoryGet(ctx, email).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Load Contact History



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
	email := "email_example" // string | The contact's email address.
	limit := int32(56) // int32 | How many events to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many events to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsByEmailHistoryGet(context.Background(), email).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsByEmailHistoryGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsByEmailHistoryGet`: ContactHistoryEventListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsByEmailHistoryGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | The contact&#39;s email address. | 

### Other Parameters

Other parameters are passed through a pointer to a apiContactsByEmailHistoryGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many events to return. | [default to 50]
 **offset** | **int32** | How many events to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactHistoryEventListApi5Envelope**](ContactHistoryEventListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsByEmailPatch

> ContactDetailsApi5Envelope ContactsByEmailPatch(ctx, email).ContactChanges(contactChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Contact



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
	email := "email_example" // string | The contact's email address.
	contactChanges := *openapiclient.NewContactChanges() // ContactChanges | The fields to change.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsByEmailPatch(context.Background(), email).ContactChanges(contactChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsByEmailPatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsByEmailPatch`: ContactDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsByEmailPatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | The contact&#39;s email address. | 

### Other Parameters

Other parameters are passed through a pointer to a apiContactsByEmailPatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **contactChanges** | [**ContactChanges**](ContactChanges.md) | The fields to change. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactDetailsApi5Envelope**](ContactDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsDeleteByRulePost

> ContactsDeletedApi5Envelope ContactsDeleteByRulePost(ctx).ContactSelectionByRule(contactSelectionByRule).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Contacts by Rule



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
	contactSelectionByRule := *openapiclient.NewContactSelectionByRule("Rule_example") // ContactSelectionByRule | The rule that selects the contacts to delete.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsDeleteByRulePost(context.Background()).ContactSelectionByRule(contactSelectionByRule).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsDeleteByRulePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsDeleteByRulePost`: ContactsDeletedApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsDeleteByRulePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsDeleteByRulePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactSelectionByRule** | [**ContactSelectionByRule**](ContactSelectionByRule.md) | The rule that selects the contacts to delete. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactsDeletedApi5Envelope**](ContactsDeletedApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsDeletePost

> ContactDeletionsApi5Envelope ContactsDeletePost(ctx).ContactSelectionByEmails(contactSelectionByEmails).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Contacts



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
	contactSelectionByEmails := *openapiclient.NewContactSelectionByEmails([]string{"Emails_example"}) // ContactSelectionByEmails | Addresses of the contacts to delete.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsDeletePost(context.Background()).ContactSelectionByEmails(contactSelectionByEmails).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsDeletePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsDeletePost`: ContactDeletionsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsDeletePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsDeletePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactSelectionByEmails** | [**ContactSelectionByEmails**](ContactSelectionByEmails.md) | Addresses of the contacts to delete. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactDeletionsApi5Envelope**](ContactDeletionsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsExportAllPost

> ContactExportApi5Envelope ContactsExportAllPost(ctx).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Export All Contacts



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
	fileFormat := openapiclient.ContactExportFileFormat("Csv") // ContactExportFileFormat | The file's format. (optional) (default to "Csv")
	compressionFormat := openapiclient.ContactExportCompressionFormat("None") // ContactExportCompressionFormat | The file's compression. (optional) (default to "None")
	fileName := "fileName_example" // string | The file's name; the format's extension is added when missing. contacts.csv, for example, when left out. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsExportAllPost(context.Background()).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsExportAllPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsExportAllPost`: ContactExportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsExportAllPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsExportAllPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **fileFormat** | [**ContactExportFileFormat**](ContactExportFileFormat.md) | The file&#39;s format. | [default to &quot;Csv&quot;]
 **compressionFormat** | [**ContactExportCompressionFormat**](ContactExportCompressionFormat.md) | The file&#39;s compression. | [default to &quot;None&quot;]
 **fileName** | **string** | The file&#39;s name; the format&#39;s extension is added when missing. contacts.csv, for example, when left out. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactExportApi5Envelope**](ContactExportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsExportByIdStatusGet

> ContactExportStatusApi5Envelope ContactsExportByIdStatusGet(ctx, id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Contact Export Status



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | The export's id, as the export operation returned it.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsExportByIdStatusGet(context.Background(), id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsExportByIdStatusGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsExportByIdStatusGet`: ContactExportStatusApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsExportByIdStatusGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | The export&#39;s id, as the export operation returned it. | 

### Other Parameters

Other parameters are passed through a pointer to a apiContactsExportByIdStatusGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactExportStatusApi5Envelope**](ContactExportStatusApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsExportByRulePost

> ContactExportApi5Envelope ContactsExportByRulePost(ctx).ContactSelectionByRule(contactSelectionByRule).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Export Contacts by Rule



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
	contactSelectionByRule := *openapiclient.NewContactSelectionByRule("Rule_example") // ContactSelectionByRule | The rule that selects the contacts to export.
	fileFormat := openapiclient.ContactExportFileFormat("Csv") // ContactExportFileFormat | The file's format. (optional) (default to "Csv")
	compressionFormat := openapiclient.ContactExportCompressionFormat("None") // ContactExportCompressionFormat | The file's compression. (optional) (default to "None")
	fileName := "fileName_example" // string | The file's name; the format's extension is added when missing. contacts.csv, for example, when left out. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsExportByRulePost(context.Background()).ContactSelectionByRule(contactSelectionByRule).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsExportByRulePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsExportByRulePost`: ContactExportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsExportByRulePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsExportByRulePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactSelectionByRule** | [**ContactSelectionByRule**](ContactSelectionByRule.md) | The rule that selects the contacts to export. | 
 **fileFormat** | [**ContactExportFileFormat**](ContactExportFileFormat.md) | The file&#39;s format. | [default to &quot;Csv&quot;]
 **compressionFormat** | [**ContactExportCompressionFormat**](ContactExportCompressionFormat.md) | The file&#39;s compression. | [default to &quot;None&quot;]
 **fileName** | **string** | The file&#39;s name; the format&#39;s extension is added when missing. contacts.csv, for example, when left out. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactExportApi5Envelope**](ContactExportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsExportPost

> ContactExportApi5Envelope ContactsExportPost(ctx).ContactSelectionByEmails(contactSelectionByEmails).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Export Contacts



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
	contactSelectionByEmails := *openapiclient.NewContactSelectionByEmails([]string{"Emails_example"}) // ContactSelectionByEmails | Addresses of the contacts to export.
	fileFormat := openapiclient.ContactExportFileFormat("Csv") // ContactExportFileFormat | The file's format. (optional) (default to "Csv")
	compressionFormat := openapiclient.ContactExportCompressionFormat("None") // ContactExportCompressionFormat | The file's compression. (optional) (default to "None")
	fileName := "fileName_example" // string | The file's name; the format's extension is added when missing. contacts.csv, for example, when left out. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsExportPost(context.Background()).ContactSelectionByEmails(contactSelectionByEmails).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsExportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsExportPost`: ContactExportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsExportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsExportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactSelectionByEmails** | [**ContactSelectionByEmails**](ContactSelectionByEmails.md) | Addresses of the contacts to export. | 
 **fileFormat** | [**ContactExportFileFormat**](ContactExportFileFormat.md) | The file&#39;s format. | [default to &quot;Csv&quot;]
 **compressionFormat** | [**ContactExportCompressionFormat**](ContactExportCompressionFormat.md) | The file&#39;s compression. | [default to &quot;None&quot;]
 **fileName** | **string** | The file&#39;s name; the format&#39;s extension is added when missing. contacts.csv, for example, when left out. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactExportApi5Envelope**](ContactExportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsGet

> ContactDetailsListApi5Envelope ContactsGet(ctx).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Contacts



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
	limit := int32(56) // int32 | How many contacts to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many contacts to skip. offset + limit can be at most 100,000. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsGet(context.Background()).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsGet`: ContactDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many contacts to return. | [default to 50]
 **offset** | **int32** | How many contacts to skip. offset + limit can be at most 100,000. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactDetailsListApi5Envelope**](ContactDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsImportFromUrlPost

> ContactImportApi5Envelope ContactsImportFromUrlPost(ctx).ContactImportFromUrl(contactImportFromUrl).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Import Contacts from URL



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
	contactImportFromUrl := *openapiclient.NewContactImportFromUrl("FileUrl_example") // ContactImportFromUrl | Where to download the file from, and the list to add its contacts to.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsImportFromUrlPost(context.Background()).ContactImportFromUrl(contactImportFromUrl).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsImportFromUrlPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsImportFromUrlPost`: ContactImportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsImportFromUrlPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsImportFromUrlPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactImportFromUrl** | [**ContactImportFromUrl**](ContactImportFromUrl.md) | Where to download the file from, and the list to add its contacts to. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactImportApi5Envelope**](ContactImportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsImportPost

> ContactImportApi5Envelope ContactsImportPost(ctx).Body(body).ContentDisposition(contentDisposition).ListName(listName).EncodingName(encodingName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Import Contacts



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
	body := os.NewFile(1234, "some_file") // *os.File | Send the file's raw bytes as the whole body, not JSON or multipart, with the file's own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation's other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. The file to import, sent as the whole body.
	contentDisposition := "contentDisposition_example" // string | The file's name, as attachment; filename=\"name.ext\" (or filename*= for a non-ASCII name). (optional)
	listName := "listName_example" // string | The exact name of an existing list to add the contacts to. Leave out to add them to no list. (optional)
	encodingName := "encodingName_example" // string | The file's text encoding, such as utf-8 or iso-8859-1; utf-8 when left out. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsImportPost(context.Background()).Body(body).ContentDisposition(contentDisposition).ListName(listName).EncodingName(encodingName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsImportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsImportPost`: ContactImportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsImportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsImportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | ***os.File** | Send the file&#39;s raw bytes as the whole body, not JSON or multipart, with the file&#39;s own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation&#39;s other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. The file to import, sent as the whole body. | 
 **contentDisposition** | **string** | The file&#39;s name, as attachment; filename&#x3D;\&quot;name.ext\&quot; (or filename*&#x3D; for a non-ASCII name). | 
 **listName** | **string** | The exact name of an existing list to add the contacts to. Leave out to add them to no list. | 
 **encodingName** | **string** | The file&#39;s text encoding, such as utf-8 or iso-8859-1; utf-8 when left out. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactImportApi5Envelope**](ContactImportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/octet-stream
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ContactsPost

> ContactAdditionsApi5Envelope ContactsPost(ctx).ContactsToAdd(contactsToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Contacts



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
	contactsToAdd := *openapiclient.NewContactsToAdd([]openapiclient.ContactToAdd{*openapiclient.NewContactToAdd("Email_example")}) // ContactsToAdd | The contacts to add, and the lists to add them to.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContactsAPI.ContactsPost(context.Background()).ContactsToAdd(contactsToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContactsAPI.ContactsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ContactsPost`: ContactAdditionsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `ContactsAPI.ContactsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContactsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contactsToAdd** | [**ContactsToAdd**](ContactsToAdd.md) | The contacts to add, and the lists to add them to. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**ContactAdditionsApi5Envelope**](ContactAdditionsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

