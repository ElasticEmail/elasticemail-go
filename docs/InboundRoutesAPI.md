# \InboundRoutesAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**InboundroutesByRouteidDelete**](InboundRoutesAPI.md#InboundroutesByRouteidDelete) | **Delete** /inbound-routes/{routeId} | Delete Inbound Route
[**InboundroutesByRouteidGet**](InboundRoutesAPI.md#InboundroutesByRouteidGet) | **Get** /inbound-routes/{routeId} | Load Inbound Route
[**InboundroutesByRouteidPatch**](InboundRoutesAPI.md#InboundroutesByRouteidPatch) | **Patch** /inbound-routes/{routeId} | Update Inbound Route
[**InboundroutesGet**](InboundRoutesAPI.md#InboundroutesGet) | **Get** /inbound-routes | List Inbound Routes
[**InboundroutesOrderPut**](InboundRoutesAPI.md#InboundroutesOrderPut) | **Put** /inbound-routes/order | Change Inbound Route Order
[**InboundroutesPost**](InboundRoutesAPI.md#InboundroutesPost) | **Post** /inbound-routes | Add Inbound Route



## InboundroutesByRouteidDelete

> Api5Envelope InboundroutesByRouteidDelete(ctx, routeId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Inbound Route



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
	routeId := "routeId_example" // string | Identifier of the route (a UUID), as returned when it was added.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesByRouteidDelete(context.Background(), routeId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesByRouteidDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesByRouteidDelete`: Api5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesByRouteidDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**routeId** | **string** | Identifier of the route (a UUID), as returned when it was added. | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesByRouteidDeleteRequest struct via the builder pattern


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


## InboundroutesByRouteidGet

> InboundRouteDetailsApi5Envelope InboundroutesByRouteidGet(ctx, routeId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Load Inbound Route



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
	routeId := "routeId_example" // string | Identifier of the route (a UUID), as returned when it was added.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesByRouteidGet(context.Background(), routeId).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesByRouteidGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesByRouteidGet`: InboundRouteDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesByRouteidGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**routeId** | **string** | Identifier of the route (a UUID), as returned when it was added. | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesByRouteidGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**InboundRouteDetailsApi5Envelope**](InboundRouteDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundroutesByRouteidPatch

> InboundRouteDetailsApi5Envelope InboundroutesByRouteidPatch(ctx, routeId).InboundRouteChanges(inboundRouteChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Inbound Route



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
	routeId := "routeId_example" // string | Identifier of the route (a UUID), as returned when it was added.
	inboundRouteChanges := *openapiclient.NewInboundRouteChanges() // InboundRouteChanges | Values to change
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesByRouteidPatch(context.Background(), routeId).InboundRouteChanges(inboundRouteChanges).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesByRouteidPatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesByRouteidPatch`: InboundRouteDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesByRouteidPatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**routeId** | **string** | Identifier of the route (a UUID), as returned when it was added. | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesByRouteidPatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **inboundRouteChanges** | [**InboundRouteChanges**](InboundRouteChanges.md) | Values to change | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**InboundRouteDetailsApi5Envelope**](InboundRouteDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundroutesGet

> InboundRouteDetailsListApi5Envelope InboundroutesGet(ctx).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Inbound Routes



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
	limit := int32(56) // int32 | How many routes to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many routes to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesGet(context.Background()).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesGet`: InboundRouteDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many routes to return. | [default to 50]
 **offset** | **int32** | How many routes to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**InboundRouteDetailsListApi5Envelope**](InboundRouteDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundroutesOrderPut

> InboundRouteDetailsListApi5Envelope InboundroutesOrderPut(ctx).InboundRouteOrder(inboundRouteOrder).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Change Inbound Route Order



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
	inboundRouteOrder := *openapiclient.NewInboundRouteOrder([]string{"RouteIds_example"}) // InboundRouteOrder | The new order
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesOrderPut(context.Background()).InboundRouteOrder(inboundRouteOrder).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesOrderPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesOrderPut`: InboundRouteDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesOrderPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesOrderPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **inboundRouteOrder** | [**InboundRouteOrder**](InboundRouteOrder.md) | The new order | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**InboundRouteDetailsListApi5Envelope**](InboundRouteDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundroutesPost

> InboundRouteDetailsApi5Envelope InboundroutesPost(ctx).InboundRouteToAdd(inboundRouteToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Inbound Route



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
	inboundRouteToAdd := *openapiclient.NewInboundRouteToAdd("Name_example", openapiclient.InboundFilterType("EmailAddress"), "Filter_example", openapiclient.InboundAction("ForwardToEmail")) // InboundRouteToAdd | Route to add
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InboundRoutesAPI.InboundroutesPost(context.Background()).InboundRouteToAdd(inboundRouteToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InboundRoutesAPI.InboundroutesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundroutesPost`: InboundRouteDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `InboundRoutesAPI.InboundroutesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundroutesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **inboundRouteToAdd** | [**InboundRouteToAdd**](InboundRouteToAdd.md) | Route to add | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**InboundRouteDetailsApi5Envelope**](InboundRouteDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

