# \DomainsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DomainsByDomainDelete**](DomainsAPI.md#DomainsByDomainDelete) | **Delete** /domains/{domain} | Delete Domain
[**DomainsByDomainDkimPost**](DomainsAPI.md#DomainsByDomainDkimPost) | **Post** /domains/{domain}/dkim | Generate DKIM Keys
[**DomainsByDomainGet**](DomainsAPI.md#DomainsByDomainGet) | **Get** /domains/{domain} | Load Domain
[**DomainsByDomainPut**](DomainsAPI.md#DomainsByDomainPut) | **Put** /domains/{domain} | Update Domain
[**DomainsByDomainRestrictedGet**](DomainsAPI.md#DomainsByDomainRestrictedGet) | **Get** /domains/{domain}/restricted | Check Domain Restriction
[**DomainsByDomainVerificationPut**](DomainsAPI.md#DomainsByDomainVerificationPut) | **Put** /domains/{domain}/verification | Verify Domain
[**DomainsByEmailDefaultPatch**](DomainsAPI.md#DomainsByEmailDefaultPatch) | **Patch** /domains/{email}/default | Set Default Sender
[**DomainsGet**](DomainsAPI.md#DomainsGet) | **Get** /domains | List Domains
[**DomainsPost**](DomainsAPI.md#DomainsPost) | **Post** /domains | Add Domain



## DomainsByDomainDelete

> DomainDetailsApi5Envelope DomainsByDomainDelete(ctx, domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Domain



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainDelete(context.Background(), domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainDelete`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByDomainDkimPost

> DomainDkimRecordApi5Envelope DomainsByDomainDkimPost(ctx, domain).Selector(selector).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Generate DKIM Keys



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	selector := "selector_example" // string | DKIM selector the record is published under. Defaults to \"api\". (optional) (default to "api")
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainDkimPost(context.Background(), domain).Selector(selector).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainDkimPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainDkimPost`: DomainDkimRecordApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainDkimPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainDkimPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **selector** | **string** | DKIM selector the record is published under. Defaults to \&quot;api\&quot;. | [default to &quot;api&quot;]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDkimRecordApi5Envelope**](DomainDkimRecordApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByDomainGet

> DomainDetailsApi5Envelope DomainsByDomainGet(ctx, domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Load Domain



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainGet(context.Background(), domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainGet`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByDomainPut

> DomainDetailsApi5Envelope DomainsByDomainPut(ctx, domain).DomainToUpdate(domainToUpdate).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Domain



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	domainToUpdate := *openapiclient.NewDomainToUpdate() // DomainToUpdate | Values to apply
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainPut(context.Background(), domain).DomainToUpdate(domainToUpdate).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainPut`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **domainToUpdate** | [**DomainToUpdate**](DomainToUpdate.md) | Values to apply | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByDomainRestrictedGet

> DomainRestrictionApi5Envelope DomainsByDomainRestrictedGet(ctx, domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Check Domain Restriction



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainRestrictedGet(context.Background(), domain).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainRestrictedGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainRestrictedGet`: DomainRestrictionApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainRestrictedGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainRestrictedGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainRestrictionApi5Envelope**](DomainRestrictionApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByDomainVerificationPut

> DomainDetailsApi5Envelope DomainsByDomainVerificationPut(ctx, domain).TrackingType(trackingType).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Verify Domain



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
	domain := "domain_example" // string | Domain name, e.g. example.com
	trackingType := openapiclient.DomainTrackingType("None") // DomainTrackingType | Tracking set-up to verify against (optional) (default to "Http")
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByDomainVerificationPut(context.Background(), domain).TrackingType(trackingType).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByDomainVerificationPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByDomainVerificationPut`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByDomainVerificationPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**domain** | **string** | Domain name, e.g. example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByDomainVerificationPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **trackingType** | [**DomainTrackingType**](DomainTrackingType.md) | Tracking set-up to verify against | [default to &quot;Http&quot;]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsByEmailDefaultPatch

> DomainDetailsApi5Envelope DomainsByEmailDefaultPatch(ctx, email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Set Default Sender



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
	email := "email_example" // string | Address to send from by default, e.g. mail@example.com
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsByEmailDefaultPatch(context.Background(), email).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsByEmailDefaultPatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsByEmailDefaultPatch`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsByEmailDefaultPatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**email** | **string** | Address to send from by default, e.g. mail@example.com | 

### Other Parameters

Other parameters are passed through a pointer to a apiDomainsByEmailDefaultPatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsGet

> DomainDetailsListApi5Envelope DomainsGet(ctx).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Domains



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
	limit := int32(56) // int32 | How many domains to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many domains to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsGet(context.Background()).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsGet`: DomainDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDomainsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many domains to return. | [default to 50]
 **offset** | **int32** | How many domains to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsListApi5Envelope**](DomainDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DomainsPost

> DomainDetailsApi5Envelope DomainsPost(ctx).DomainToAdd(domainToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Domain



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
	domainToAdd := *openapiclient.NewDomainToAdd("Name_example") // DomainToAdd | Domain to add
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainsAPI.DomainsPost(context.Background()).DomainToAdd(domainToAdd).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainsAPI.DomainsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DomainsPost`: DomainDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `DomainsAPI.DomainsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDomainsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **domainToAdd** | [**DomainToAdd**](DomainToAdd.md) | Domain to add | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**DomainDetailsApi5Envelope**](DomainDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

