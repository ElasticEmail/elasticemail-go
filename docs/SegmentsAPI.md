# \SegmentsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SegmentsBySegmentnameDelete**](SegmentsAPI.md#SegmentsBySegmentnameDelete) | **Delete** /segments/{segmentName} | Delete Segment
[**SegmentsBySegmentnameGet**](SegmentsAPI.md#SegmentsBySegmentnameGet) | **Get** /segments/{segmentName} | Get Segment
[**SegmentsBySegmentnamePatch**](SegmentsAPI.md#SegmentsBySegmentnamePatch) | **Patch** /segments/{segmentName} | Update Segment
[**SegmentsGet**](SegmentsAPI.md#SegmentsGet) | **Get** /segments | List Segments
[**SegmentsPost**](SegmentsAPI.md#SegmentsPost) | **Post** /segments | Add Segment



## SegmentsBySegmentnameDelete

> Api5Envelope SegmentsBySegmentnameDelete(ctx, segmentName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Segment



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
	segmentName := "segmentName_example" // string | Exact segment name.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SegmentsAPI.SegmentsBySegmentnameDelete(context.Background(), segmentName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SegmentsAPI.SegmentsBySegmentnameDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SegmentsBySegmentnameDelete`: Api5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SegmentsAPI.SegmentsBySegmentnameDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**segmentName** | **string** | Exact segment name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSegmentsBySegmentnameDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**Api5Envelope**](Api5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SegmentsBySegmentnameGet

> SegmentDetailsApi5Envelope SegmentsBySegmentnameGet(ctx, segmentName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Segment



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
	segmentName := "segmentName_example" // string | Exact segment name.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SegmentsAPI.SegmentsBySegmentnameGet(context.Background(), segmentName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SegmentsAPI.SegmentsBySegmentnameGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SegmentsBySegmentnameGet`: SegmentDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SegmentsAPI.SegmentsBySegmentnameGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**segmentName** | **string** | Exact segment name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSegmentsBySegmentnameGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SegmentDetailsApi5Envelope**](SegmentDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SegmentsBySegmentnamePatch

> SegmentDetailsApi5Envelope SegmentsBySegmentnamePatch(ctx, segmentName).SegmentChanges(segmentChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Segment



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
	segmentName := "segmentName_example" // string | Exact current segment name.
	segmentChanges := *openapiclient.NewSegmentChanges() // SegmentChanges | Values to change.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SegmentsAPI.SegmentsBySegmentnamePatch(context.Background(), segmentName).SegmentChanges(segmentChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SegmentsAPI.SegmentsBySegmentnamePatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SegmentsBySegmentnamePatch`: SegmentDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SegmentsAPI.SegmentsBySegmentnamePatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**segmentName** | **string** | Exact current segment name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSegmentsBySegmentnamePatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **segmentChanges** | [**SegmentChanges**](SegmentChanges.md) | Values to change. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SegmentDetailsApi5Envelope**](SegmentDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SegmentsGet

> SegmentDetailsListApi5Envelope SegmentsGet(ctx).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Segments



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
	limit := int32(56) // int32 | How many segments to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many segments to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SegmentsAPI.SegmentsGet(context.Background()).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SegmentsAPI.SegmentsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SegmentsGet`: SegmentDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SegmentsAPI.SegmentsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSegmentsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many segments to return. | [default to 50]
 **offset** | **int32** | How many segments to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SegmentDetailsListApi5Envelope**](SegmentDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SegmentsPost

> SegmentDetailsApi5Envelope SegmentsPost(ctx).SegmentToAdd(segmentToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Segment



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
	segmentToAdd := *openapiclient.NewSegmentToAdd("Name_example", "Rule_example") // SegmentToAdd | The segment to create.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SegmentsAPI.SegmentsPost(context.Background()).SegmentToAdd(segmentToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SegmentsAPI.SegmentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SegmentsPost`: SegmentDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `SegmentsAPI.SegmentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSegmentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **segmentToAdd** | [**SegmentToAdd**](SegmentToAdd.md) | The segment to create. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**SegmentDetailsApi5Envelope**](SegmentDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

