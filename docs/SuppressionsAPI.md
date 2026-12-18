# \SuppressionsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SuppressionsBouncesGet**](SuppressionsAPI.md#SuppressionsBouncesGet) | **Get** /suppressions/bounces | List Bounced Suppressions
[**SuppressionsBouncesImportPost**](SuppressionsAPI.md#SuppressionsBouncesImportPost) | **Post** /suppressions/bounces/import | Import Bounced Suppressions
[**SuppressionsBouncesPost**](SuppressionsAPI.md#SuppressionsBouncesPost) | **Post** /suppressions/bounces | Add Bounced Suppressions
[**SuppressionsByEmailDelete**](SuppressionsAPI.md#SuppressionsByEmailDelete) | **Delete** /suppressions/{email} | Delete Suppression
[**SuppressionsByEmailGet**](SuppressionsAPI.md#SuppressionsByEmailGet) | **Get** /suppressions/{email} | Get Suppression
[**SuppressionsComplaintsGet**](SuppressionsAPI.md#SuppressionsComplaintsGet) | **Get** /suppressions/complaints | List Complaint Suppressions
[**SuppressionsComplaintsImportPost**](SuppressionsAPI.md#SuppressionsComplaintsImportPost) | **Post** /suppressions/complaints/import | Import Complaint Suppressions
[**SuppressionsComplaintsPost**](SuppressionsAPI.md#SuppressionsComplaintsPost) | **Post** /suppressions/complaints | Add Complaint Suppressions
[**SuppressionsGet**](SuppressionsAPI.md#SuppressionsGet) | **Get** /suppressions | List Suppressions
[**SuppressionsPost**](SuppressionsAPI.md#SuppressionsPost) | **Post** /suppressions | Add Suppressions
[**SuppressionsUnsubscribesGet**](SuppressionsAPI.md#SuppressionsUnsubscribesGet) | **Get** /suppressions/unsubscribes | List Unsubscribed Suppressions
[**SuppressionsUnsubscribesImportPost**](SuppressionsAPI.md#SuppressionsUnsubscribesImportPost) | **Post** /suppressions/unsubscribes/import | Import Unsubscribed Suppressions
[**SuppressionsUnsubscribesPost**](SuppressionsAPI.md#SuppressionsUnsubscribesPost) | **Post** /suppressions/unsubscribes | Add Unsubscribed Suppressions



## SuppressionsBouncesGet

> SuppressionListApi5Envelope SuppressionsBouncesGet(ctx).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Bounced Suppressions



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
	search := "search_example" // string | Optional text in the recipient address. (optional)
	limit := int32(56) // int32 | How many suppressions to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many suppressions to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsBouncesGet(context.Background()).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsBouncesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsBouncesGet`: SuppressionListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsBouncesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsBouncesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **search** | **string** | Optional text in the recipient address. | 
 **limit** | **int32** | How many suppressions to return. | [default to 50]
 **offset** | **int32** | How many suppressions to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionListApi5Envelope**](SuppressionListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsBouncesImportPost

> SuppressionImportApi5Envelope SuppressionsBouncesImportPost(ctx).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Import Bounced Suppressions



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
	body := os.NewFile(1234, "some_file") // *os.File | Send the file's raw bytes as the whole body, not JSON or multipart, with the file's own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation's other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body.
	contentDisposition := "contentDisposition_example" // string | The file's name, as attachment; filename=\"name.ext\" (or filename*= for a non-ASCII name). (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsBouncesImportPost(context.Background()).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsBouncesImportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsBouncesImportPost`: SuppressionImportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsBouncesImportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsBouncesImportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | ***os.File** | Send the file&#39;s raw bytes as the whole body, not JSON or multipart, with the file&#39;s own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation&#39;s other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body. | 
 **contentDisposition** | **string** | The file&#39;s name, as attachment; filename&#x3D;\&quot;name.ext\&quot; (or filename*&#x3D; for a non-ASCII name). | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionImportApi5Envelope**](SuppressionImportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/octet-stream
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsBouncesPost

> SuppressionsAddedApi5Envelope SuppressionsBouncesPost(ctx).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Bounced Suppressions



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
	emailsToSuppress := *openapiclient.NewEmailsToSuppress([]string{"Emails_example"}) // EmailsToSuppress | Addresses to suppress.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsBouncesPost(context.Background()).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsBouncesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsBouncesPost`: SuppressionsAddedApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsBouncesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsBouncesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **emailsToSuppress** | [**EmailsToSuppress**](EmailsToSuppress.md) | Addresses to suppress. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionsAddedApi5Envelope**](SuppressionsAddedApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsByEmailDelete

> SuppressionApi5Envelope SuppressionsByEmailDelete(ctx, email).HumanApproved(humanApproved).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Suppression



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
	email := "email_example" // string | Suppressed email address to remove.
	humanApproved := true // bool | Set to true only after a person has approved removal after inspecting the suppression. This confirmation is not independently verifiable by the API. (optional) (default to false)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsByEmailDelete(context.Background(), email).HumanApproved(humanApproved).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsByEmailDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsByEmailDelete`: SuppressionApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsByEmailDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | Suppressed email address to remove. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsByEmailDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **humanApproved** | **bool** | Set to true only after a person has approved removal after inspecting the suppression. This confirmation is not independently verifiable by the API. | [default to false]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionApi5Envelope**](SuppressionApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsByEmailGet

> SuppressionApi5Envelope SuppressionsByEmailGet(ctx, email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Suppression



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
	email := "email_example" // string | Suppressed email address.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsByEmailGet(context.Background(), email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsByEmailGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsByEmailGet`: SuppressionApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsByEmailGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | Suppressed email address. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsByEmailGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionApi5Envelope**](SuppressionApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsComplaintsGet

> SuppressionListApi5Envelope SuppressionsComplaintsGet(ctx).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Complaint Suppressions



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
	search := "search_example" // string | Optional text in the recipient address. (optional)
	limit := int32(56) // int32 | How many suppressions to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many suppressions to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsComplaintsGet(context.Background()).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsComplaintsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsComplaintsGet`: SuppressionListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsComplaintsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsComplaintsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **search** | **string** | Optional text in the recipient address. | 
 **limit** | **int32** | How many suppressions to return. | [default to 50]
 **offset** | **int32** | How many suppressions to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionListApi5Envelope**](SuppressionListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsComplaintsImportPost

> SuppressionImportApi5Envelope SuppressionsComplaintsImportPost(ctx).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Import Complaint Suppressions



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
	body := os.NewFile(1234, "some_file") // *os.File | Send the file's raw bytes as the whole body, not JSON or multipart, with the file's own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation's other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body.
	contentDisposition := "contentDisposition_example" // string | The file's name, as attachment; filename=\"name.ext\" (or filename*= for a non-ASCII name). (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsComplaintsImportPost(context.Background()).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsComplaintsImportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsComplaintsImportPost`: SuppressionImportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsComplaintsImportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsComplaintsImportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | ***os.File** | Send the file&#39;s raw bytes as the whole body, not JSON or multipart, with the file&#39;s own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation&#39;s other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body. | 
 **contentDisposition** | **string** | The file&#39;s name, as attachment; filename&#x3D;\&quot;name.ext\&quot; (or filename*&#x3D; for a non-ASCII name). | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionImportApi5Envelope**](SuppressionImportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/octet-stream
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsComplaintsPost

> SuppressionsAddedApi5Envelope SuppressionsComplaintsPost(ctx).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Complaint Suppressions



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
	emailsToSuppress := *openapiclient.NewEmailsToSuppress([]string{"Emails_example"}) // EmailsToSuppress | Addresses to suppress.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsComplaintsPost(context.Background()).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsComplaintsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsComplaintsPost`: SuppressionsAddedApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsComplaintsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsComplaintsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **emailsToSuppress** | [**EmailsToSuppress**](EmailsToSuppress.md) | Addresses to suppress. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionsAddedApi5Envelope**](SuppressionsAddedApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsGet

> SuppressionListApi5Envelope SuppressionsGet(ctx).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Suppressions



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
	limit := int32(56) // int32 | How many suppressions to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many suppressions to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsGet(context.Background()).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsGet`: SuppressionListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many suppressions to return. | [default to 50]
 **offset** | **int32** | How many suppressions to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionListApi5Envelope**](SuppressionListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsPost

> SuppressionsAddedApi5Envelope SuppressionsPost(ctx).SuppressionsToAdd(suppressionsToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Suppressions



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
	suppressionsToAdd := *openapiclient.NewSuppressionsToAdd([]string{"Emails_example"}, openapiclient.SuppressionType("Bounced")) // SuppressionsToAdd | Addresses and the reason to suppress them.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsPost(context.Background()).SuppressionsToAdd(suppressionsToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsPost`: SuppressionsAddedApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **suppressionsToAdd** | [**SuppressionsToAdd**](SuppressionsToAdd.md) | Addresses and the reason to suppress them. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionsAddedApi5Envelope**](SuppressionsAddedApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsUnsubscribesGet

> SuppressionListApi5Envelope SuppressionsUnsubscribesGet(ctx).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Unsubscribed Suppressions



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
	search := "search_example" // string | Optional text in the recipient address. (optional)
	limit := int32(56) // int32 | How many suppressions to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many suppressions to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsUnsubscribesGet(context.Background()).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsUnsubscribesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsUnsubscribesGet`: SuppressionListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsUnsubscribesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsUnsubscribesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **search** | **string** | Optional text in the recipient address. | 
 **limit** | **int32** | How many suppressions to return. | [default to 50]
 **offset** | **int32** | How many suppressions to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionListApi5Envelope**](SuppressionListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsUnsubscribesImportPost

> SuppressionImportApi5Envelope SuppressionsUnsubscribesImportPost(ctx).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Import Unsubscribed Suppressions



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
	body := os.NewFile(1234, "some_file") // *os.File | Send the file's raw bytes as the whole body, not JSON or multipart, with the file's own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation's other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body.
	contentDisposition := "contentDisposition_example" // string | The file's name, as attachment; filename=\"name.ext\" (or filename*= for a non-ASCII name). (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsUnsubscribesImportPost(context.Background()).Body(body).ContentDisposition(contentDisposition).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsUnsubscribesImportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsUnsubscribesImportPost`: SuppressionImportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsUnsubscribesImportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsUnsubscribesImportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | ***os.File** | Send the file&#39;s raw bytes as the whole body, not JSON or multipart, with the file&#39;s own Content-Type (such as application/pdf, or application/octet-stream) and its name in a Content-Disposition header; give the operation&#39;s other values as query parameters. A file that is itself JSON goes as application/octet-stream, since a JSON body is taken for a mistake, such as base64 in JSON. File to import, sent as the whole body. | 
 **contentDisposition** | **string** | The file&#39;s name, as attachment; filename&#x3D;\&quot;name.ext\&quot; (or filename*&#x3D; for a non-ASCII name). | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionImportApi5Envelope**](SuppressionImportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/octet-stream
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SuppressionsUnsubscribesPost

> SuppressionsAddedApi5Envelope SuppressionsUnsubscribesPost(ctx).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Unsubscribed Suppressions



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
	emailsToSuppress := *openapiclient.NewEmailsToSuppress([]string{"Emails_example"}) // EmailsToSuppress | Addresses to suppress.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SuppressionsAPI.SuppressionsUnsubscribesPost(context.Background()).EmailsToSuppress(emailsToSuppress).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SuppressionsAPI.SuppressionsUnsubscribesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SuppressionsUnsubscribesPost`: SuppressionsAddedApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SuppressionsAPI.SuppressionsUnsubscribesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSuppressionsUnsubscribesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **emailsToSuppress** | [**EmailsToSuppress**](EmailsToSuppress.md) | Addresses to suppress. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SuppressionsAddedApi5Envelope**](SuppressionsAddedApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

