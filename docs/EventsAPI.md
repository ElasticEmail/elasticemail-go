# \EventsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**EventsByTransactionidGet**](EventsAPI.md#EventsByTransactionidGet) | **Get** /events/{transactionId} | List Transaction Events
[**EventsChannelsByNameExportPost**](EventsAPI.md#EventsChannelsByNameExportPost) | **Post** /events/channels/{name}/export | Export Channel Events
[**EventsChannelsByNameGet**](EventsAPI.md#EventsChannelsByNameGet) | **Get** /events/channels/{name} | List Channel Events
[**EventsChannelsExportByIdStatusGet**](EventsAPI.md#EventsChannelsExportByIdStatusGet) | **Get** /events/channels/export/{id}/status | Get Channel Event Export Status
[**EventsExportByIdStatusGet**](EventsAPI.md#EventsExportByIdStatusGet) | **Get** /events/export/{id}/status | Get Event Export Status
[**EventsExportPost**](EventsAPI.md#EventsExportPost) | **Post** /events/export | Export Events
[**EventsGet**](EventsAPI.md#EventsGet) | **Get** /events | List Events
[**EventsMessagesByMsgidGet**](EventsAPI.md#EventsMessagesByMsgidGet) | **Get** /events/messages/{msgid} | Load Message Event History



## EventsByTransactionidGet

> EventDetailsListApi5Envelope EventsByTransactionidGet(ctx, transactionId).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Transaction Events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	transactionId := "transactionId_example" // string | Transaction identifier returned when the email was sent.
	from := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. (optional)
	to := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. (optional)
	orderBy := openapiclient.EventOrderBy("DateDescending") // EventOrderBy | Ordering for event timestamps. (optional) (default to "DateDescending")
	limit := int32(56) // int32 | How many events to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many matching events to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsByTransactionidGet(context.Background(), transactionId).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsByTransactionidGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsByTransactionidGet`: EventDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsByTransactionidGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**transactionId** | **string** | Transaction identifier returned when the email was sent. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsByTransactionidGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **from** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. | 
 **to** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. | 
 **orderBy** | [**EventOrderBy**](EventOrderBy.md) | Ordering for event timestamps. | [default to &quot;DateDescending&quot;]
 **limit** | **int32** | How many events to return. | [default to 50]
 **offset** | **int32** | How many matching events to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventDetailsListApi5Envelope**](EventDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsChannelsByNameExportPost

> EventExportApi5Envelope EventsChannelsByNameExportPost(ctx, name).EventTypes(eventTypes).From(from).To(to).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Export Channel Events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	name := "name_example" // string | Name of the channel whose events are exported.
	eventTypes := []openapiclient.EventType{openapiclient.EventType("Submission")} // []EventType | Event types to include. Omit to include every public event type. (optional)
	from := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. (optional)
	to := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. (optional)
	fileFormat := openapiclient.EventExportFileFormat("Csv") // EventExportFileFormat | Format of the generated export file. (optional) (default to "Csv")
	compressionFormat := openapiclient.EventExportCompressionFormat("None") // EventExportCompressionFormat | Compression applied to the generated export file. (optional) (default to "None")
	fileName := "fileName_example" // string | Optional name for the generated export file. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsChannelsByNameExportPost(context.Background(), name).EventTypes(eventTypes).From(from).To(to).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsChannelsByNameExportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsChannelsByNameExportPost`: EventExportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsChannelsByNameExportPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**name** | **string** | Name of the channel whose events are exported. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsChannelsByNameExportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **eventTypes** | [**[]EventType**](EventType.md) | Event types to include. Omit to include every public event type. | 
 **from** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. | 
 **to** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. | 
 **fileFormat** | [**EventExportFileFormat**](EventExportFileFormat.md) | Format of the generated export file. | [default to &quot;Csv&quot;]
 **compressionFormat** | [**EventExportCompressionFormat**](EventExportCompressionFormat.md) | Compression applied to the generated export file. | [default to &quot;None&quot;]
 **fileName** | **string** | Optional name for the generated export file. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventExportApi5Envelope**](EventExportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsChannelsByNameGet

> EventDetailsListApi5Envelope EventsChannelsByNameGet(ctx, name).EventTypes(eventTypes).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Channel Events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	name := "name_example" // string | Name of the channel whose events are returned.
	eventTypes := []openapiclient.EventType{openapiclient.EventType("Submission")} // []EventType | Event types to include. Omit to include every public event type. (optional)
	from := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. (optional)
	to := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. (optional)
	orderBy := openapiclient.EventOrderBy("DateDescending") // EventOrderBy | Ordering for event timestamps. (optional) (default to "DateDescending")
	limit := int32(56) // int32 | How many events to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many matching events to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsChannelsByNameGet(context.Background(), name).EventTypes(eventTypes).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsChannelsByNameGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsChannelsByNameGet`: EventDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsChannelsByNameGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**name** | **string** | Name of the channel whose events are returned. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsChannelsByNameGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **eventTypes** | [**[]EventType**](EventType.md) | Event types to include. Omit to include every public event type. | 
 **from** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. | 
 **to** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. | 
 **orderBy** | [**EventOrderBy**](EventOrderBy.md) | Ordering for event timestamps. | [default to &quot;DateDescending&quot;]
 **limit** | **int32** | How many events to return. | [default to 50]
 **offset** | **int32** | How many matching events to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventDetailsListApi5Envelope**](EventDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsChannelsExportByIdStatusGet

> EventExportStatusApi5Envelope EventsChannelsExportByIdStatusGet(ctx, id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Channel Event Export Status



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Export identifier returned when the export was started.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsChannelsExportByIdStatusGet(context.Background(), id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsChannelsExportByIdStatusGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsChannelsExportByIdStatusGet`: EventExportStatusApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsChannelsExportByIdStatusGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Export identifier returned when the export was started. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsChannelsExportByIdStatusGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventExportStatusApi5Envelope**](EventExportStatusApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsExportByIdStatusGet

> EventExportStatusApi5Envelope EventsExportByIdStatusGet(ctx, id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Event Export Status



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Export identifier returned when the export was started.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsExportByIdStatusGet(context.Background(), id).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsExportByIdStatusGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsExportByIdStatusGet`: EventExportStatusApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsExportByIdStatusGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Export identifier returned when the export was started. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsExportByIdStatusGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventExportStatusApi5Envelope**](EventExportStatusApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsExportPost

> EventExportApi5Envelope EventsExportPost(ctx).EventTypes(eventTypes).From(from).To(to).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Export Events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	eventTypes := []openapiclient.EventType{openapiclient.EventType("Submission")} // []EventType | Event types to include. Omit to include every public event type. (optional)
	from := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. (optional)
	to := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. (optional)
	fileFormat := openapiclient.EventExportFileFormat("Csv") // EventExportFileFormat | Format of the generated export file. (optional) (default to "Csv")
	compressionFormat := openapiclient.EventExportCompressionFormat("None") // EventExportCompressionFormat | Compression applied to the generated export file. (optional) (default to "None")
	fileName := "fileName_example" // string | Optional name for the generated export file. (optional)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsExportPost(context.Background()).EventTypes(eventTypes).From(from).To(to).FileFormat(fileFormat).CompressionFormat(compressionFormat).FileName(fileName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsExportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsExportPost`: EventExportApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsExportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEventsExportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **eventTypes** | [**[]EventType**](EventType.md) | Event types to include. Omit to include every public event type. | 
 **from** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. | 
 **to** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. | 
 **fileFormat** | [**EventExportFileFormat**](EventExportFileFormat.md) | Format of the generated export file. | [default to &quot;Csv&quot;]
 **compressionFormat** | [**EventExportCompressionFormat**](EventExportCompressionFormat.md) | Compression applied to the generated export file. | [default to &quot;None&quot;]
 **fileName** | **string** | Optional name for the generated export file. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventExportApi5Envelope**](EventExportApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsGet

> EventDetailsListApi5Envelope EventsGet(ctx).EventTypes(eventTypes).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/elasticemail/elasticemail-go/v5"
)

func main() {
	eventTypes := []openapiclient.EventType{openapiclient.EventType("Submission")} // []EventType | Event types to include. Omit to include every public event type. (optional)
	from := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. (optional)
	to := time.Now() // time.Time | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. (optional)
	orderBy := openapiclient.EventOrderBy("DateDescending") // EventOrderBy | Ordering for event timestamps. (optional) (default to "DateDescending")
	limit := int32(56) // int32 | How many events to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many matching events to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsGet(context.Background()).EventTypes(eventTypes).From(from).To(to).OrderBy(orderBy).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsGet`: EventDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEventsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **eventTypes** | [**[]EventType**](EventType.md) | Event types to include. Omit to include every public event type. | 
 **from** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to start the range. | 
 **to** | **time.Time** | Inclusive RFC 3339 UTC timestamp ending in Z at which to end the range. | 
 **orderBy** | [**EventOrderBy**](EventOrderBy.md) | Ordering for event timestamps. | [default to &quot;DateDescending&quot;]
 **limit** | **int32** | How many events to return. | [default to 50]
 **offset** | **int32** | How many matching events to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**EventDetailsListApi5Envelope**](EventDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EventsMessagesByMsgidGet

> MessageEventHistoryApi5Envelope EventsMessagesByMsgidGet(ctx, msgid).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Load Message Event History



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
	msgid := "msgid_example" // string | Message identifier returned when the email was sent.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EventsAPI.EventsMessagesByMsgidGet(context.Background(), msgid).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EventsAPI.EventsMessagesByMsgidGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EventsMessagesByMsgidGet`: MessageEventHistoryApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `EventsAPI.EventsMessagesByMsgidGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**msgid** | **string** | Message identifier returned when the email was sent. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEventsMessagesByMsgidGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**MessageEventHistoryApi5Envelope**](MessageEventHistoryApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

