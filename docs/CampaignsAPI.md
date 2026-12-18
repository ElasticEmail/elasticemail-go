# \CampaignsAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CampaignsAutomationByAutomationnameTriggerPost**](CampaignsAPI.md#CampaignsAutomationByAutomationnameTriggerPost) | **Post** /campaigns/automation/{automationName}/trigger | Trigger Automation for Contact
[**CampaignsByCampaignnameDelete**](CampaignsAPI.md#CampaignsByCampaignnameDelete) | **Delete** /campaigns/{campaignName} | Delete Campaign
[**CampaignsByCampaignnameGet**](CampaignsAPI.md#CampaignsByCampaignnameGet) | **Get** /campaigns/{campaignName} | Load Campaign
[**CampaignsByCampaignnamePausePut**](CampaignsAPI.md#CampaignsByCampaignnamePausePut) | **Put** /campaigns/{campaignName}/pause | Pause Campaign
[**CampaignsByCampaignnamePut**](CampaignsAPI.md#CampaignsByCampaignnamePut) | **Put** /campaigns/{campaignName} | Update Campaign
[**CampaignsGet**](CampaignsAPI.md#CampaignsGet) | **Get** /campaigns | List Campaigns
[**CampaignsPost**](CampaignsAPI.md#CampaignsPost) | **Post** /campaigns | Add Campaign



## CampaignsAutomationByAutomationnameTriggerPost

> Api5Envelope CampaignsAutomationByAutomationnameTriggerPost(ctx, automationName).ContactEmail(contactEmail).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Trigger Automation for Contact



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
	automationName := "automationName_example" // string | Name of the automation to start.
	contactEmail := "contactEmail_example" // string | Email address of the contact to enter into the automation.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsAutomationByAutomationnameTriggerPost(context.Background(), automationName).ContactEmail(contactEmail).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsAutomationByAutomationnameTriggerPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsAutomationByAutomationnameTriggerPost`: Api5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsAutomationByAutomationnameTriggerPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**automationName** | **string** | Name of the automation to start. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsAutomationByAutomationnameTriggerPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **contactEmail** | **string** | Email address of the contact to enter into the automation. | 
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


## CampaignsByCampaignnameDelete

> Api5Envelope CampaignsByCampaignnameDelete(ctx, campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Campaign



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
	campaignName := "campaignName_example" // string | Name of the campaign to delete.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsByCampaignnameDelete(context.Background(), campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsByCampaignnameDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsByCampaignnameDelete`: Api5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsByCampaignnameDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**campaignName** | **string** | Name of the campaign to delete. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsByCampaignnameDeleteRequest struct via the builder pattern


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


## CampaignsByCampaignnameGet

> CampaignDetailsApi5Envelope CampaignsByCampaignnameGet(ctx, campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Load Campaign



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
	campaignName := "campaignName_example" // string | Name of the campaign to return.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsByCampaignnameGet(context.Background(), campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsByCampaignnameGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsByCampaignnameGet`: CampaignDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsByCampaignnameGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**campaignName** | **string** | Name of the campaign to return. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsByCampaignnameGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**CampaignDetailsApi5Envelope**](CampaignDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CampaignsByCampaignnamePausePut

> CampaignDetailsApi5Envelope CampaignsByCampaignnamePausePut(ctx, campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Pause Campaign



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
	campaignName := "campaignName_example" // string | Name of the campaign to pause.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsByCampaignnamePausePut(context.Background(), campaignName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsByCampaignnamePausePut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsByCampaignnamePausePut`: CampaignDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsByCampaignnamePausePut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**campaignName** | **string** | Name of the campaign to pause. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsByCampaignnamePausePutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**CampaignDetailsApi5Envelope**](CampaignDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CampaignsByCampaignnamePut

> CampaignDetailsApi5Envelope CampaignsByCampaignnamePut(ctx, campaignName).CampaignToSave(campaignToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Campaign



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
	campaignName := "campaignName_example" // string | Name of the campaign to replace.
	campaignToSave := *openapiclient.NewCampaignToSave(openapiclient.CampaignStatus("Deleted"), *openapiclient.NewCampaignRecipients(), []openapiclient.CampaignContent{*openapiclient.NewCampaignContent("From_example")}) // CampaignToSave | Complete replacement definition.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsByCampaignnamePut(context.Background(), campaignName).CampaignToSave(campaignToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsByCampaignnamePut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsByCampaignnamePut`: CampaignDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsByCampaignnamePut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**campaignName** | **string** | Name of the campaign to replace. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsByCampaignnamePutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **campaignToSave** | [**CampaignToSave**](CampaignToSave.md) | Complete replacement definition. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**CampaignDetailsApi5Envelope**](CampaignDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CampaignsGet

> CampaignDetailsListApi5Envelope CampaignsGet(ctx).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Campaigns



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
	search := "search_example" // string | Optional text fragment matched against campaign names. (optional)
	limit := int32(56) // int32 | How many campaigns to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many campaigns to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsGet(context.Background()).Search(search).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsGet`: CampaignDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **search** | **string** | Optional text fragment matched against campaign names. | 
 **limit** | **int32** | How many campaigns to return. | [default to 50]
 **offset** | **int32** | How many campaigns to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**CampaignDetailsListApi5Envelope**](CampaignDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CampaignsPost

> CampaignDetailsApi5Envelope CampaignsPost(ctx).CampaignToSave(campaignToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Campaign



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
	campaignToSave := *openapiclient.NewCampaignToSave(openapiclient.CampaignStatus("Deleted"), *openapiclient.NewCampaignRecipients(), []openapiclient.CampaignContent{*openapiclient.NewCampaignContent("From_example")}) // CampaignToSave | Complete campaign definition.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CampaignsAPI.CampaignsPost(context.Background()).CampaignToSave(campaignToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CampaignsAPI.CampaignsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CampaignsPost`: CampaignDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `CampaignsAPI.CampaignsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCampaignsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **campaignToSave** | [**CampaignToSave**](CampaignToSave.md) | Complete campaign definition. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**CampaignDetailsApi5Envelope**](CampaignDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

