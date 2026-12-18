# \TemplatesAPI

All URIs are relative to *https://api.elasticemail.com/v5*

Method | HTTP request | Description
------------- | ------------- | -------------
[**TemplatesByTemplatenameDelete**](TemplatesAPI.md#TemplatesByTemplatenameDelete) | **Delete** /templates/{templateName} | Delete Template
[**TemplatesByTemplatenameGet**](TemplatesAPI.md#TemplatesByTemplatenameGet) | **Get** /templates/{templateName} | Get Template
[**TemplatesByTemplatenamePut**](TemplatesAPI.md#TemplatesByTemplatenamePut) | **Put** /templates/{templateName} | Update Template
[**TemplatesCategoriesListGet**](TemplatesAPI.md#TemplatesCategoriesListGet) | **Get** /templates/categories/list | List Templates by Category
[**TemplatesGet**](TemplatesAPI.md#TemplatesGet) | **Get** /templates | List Templates
[**TemplatesPost**](TemplatesAPI.md#TemplatesPost) | **Post** /templates | Add Template



## TemplatesByTemplatenameDelete

> Api5Envelope TemplatesByTemplatenameDelete(ctx, templateName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Delete Template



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
	templateName := "templateName_example" // string | Exact template name.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesByTemplatenameDelete(context.Background(), templateName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesByTemplatenameDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesByTemplatenameDelete`: Api5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesByTemplatenameDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateName** | **string** | Exact template name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesByTemplatenameDeleteRequest struct via the builder pattern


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


## TemplatesByTemplatenameGet

> TemplateDetailsApi5Envelope TemplatesByTemplatenameGet(ctx, templateName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Get Template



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
	templateName := "templateName_example" // string | Exact template name.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesByTemplatenameGet(context.Background(), templateName).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesByTemplatenameGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesByTemplatenameGet`: TemplateDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesByTemplatenameGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateName** | **string** | Exact template name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesByTemplatenameGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**TemplateDetailsApi5Envelope**](TemplateDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TemplatesByTemplatenamePut

> TemplateDetailsApi5Envelope TemplatesByTemplatenamePut(ctx, templateName).TemplateToSave(templateToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Update Template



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
	templateName := "templateName_example" // string | Exact current template name.
	templateToSave := *openapiclient.NewTemplateToSave("Name_example", openapiclient.TemplateScope("Personal")) // TemplateToSave | Complete replacement definition.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesByTemplatenamePut(context.Background(), templateName).TemplateToSave(templateToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesByTemplatenamePut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesByTemplatenamePut`: TemplateDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesByTemplatenamePut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateName** | **string** | Exact current template name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesByTemplatenamePutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **templateToSave** | [**TemplateToSave**](TemplateToSave.md) | Complete replacement definition. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**TemplateDetailsApi5Envelope**](TemplateDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TemplatesCategoriesListGet

> TemplateCategoryItemListApi5Envelope TemplatesCategoriesListGet(ctx).Category(category).TemplateTypes(templateTypes).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Templates by Category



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
	category := []openapiclient.TemplateListCategory{openapiclient.TemplateListCategory("Personal")} // []TemplateListCategory | One or more categories to include.
	templateTypes := []openapiclient.TemplateType{openapiclient.TemplateType("RawHTML")} // []TemplateType | Editor types to include. Omit for all supported email template types. (optional)
	limit := int32(56) // int32 | How many templates to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many templates to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesCategoriesListGet(context.Background()).Category(category).TemplateTypes(templateTypes).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesCategoriesListGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesCategoriesListGet`: TemplateCategoryItemListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesCategoriesListGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesCategoriesListGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **category** | [**[]TemplateListCategory**](TemplateListCategory.md) | One or more categories to include. | 
 **templateTypes** | [**[]TemplateType**](TemplateType.md) | Editor types to include. Omit for all supported email template types. | 
 **limit** | **int32** | How many templates to return. | [default to 50]
 **offset** | **int32** | How many templates to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**TemplateCategoryItemListApi5Envelope**](TemplateCategoryItemListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TemplatesGet

> TemplateDetailsListApi5Envelope TemplatesGet(ctx).ScopeType(scopeType).TemplateTypes(templateTypes).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

List Templates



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
	scopeType := []openapiclient.TemplateScope{openapiclient.TemplateScope("Personal")} // []TemplateScope | Scopes to include. Omit to include both Personal and Global. (optional)
	templateTypes := []openapiclient.TemplateType{openapiclient.TemplateType("RawHTML")} // []TemplateType | Editor types to include. Omit to include RawHTML, DragDropEditor and TemplateEditor. (optional)
	limit := int32(56) // int32 | How many templates to return. (optional) (default to 50)
	offset := int32(56) // int32 | How many templates to skip. (optional) (default to 0)
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesGet(context.Background()).ScopeType(scopeType).TemplateTypes(templateTypes).Limit(limit).Offset(offset).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesGet`: TemplateDetailsListApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scopeType** | [**[]TemplateScope**](TemplateScope.md) | Scopes to include. Omit to include both Personal and Global. | 
 **templateTypes** | [**[]TemplateType**](TemplateType.md) | Editor types to include. Omit to include RawHTML, DragDropEditor and TemplateEditor. | 
 **limit** | **int32** | How many templates to return. | [default to 50]
 **offset** | **int32** | How many templates to skip. | [default to 0]
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**TemplateDetailsListApi5Envelope**](TemplateDetailsListApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TemplatesPost

> TemplateDetailsApi5Envelope TemplatesPost(ctx).TemplateToSave(templateToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()

Add Template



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
	templateToSave := *openapiclient.NewTemplateToSave("Name_example", openapiclient.TemplateScope("Personal")) // TemplateToSave | Template definition to create.
	xElasticEmailImpersonateAs := "xElasticEmailImpersonateAs_example" // string | Email of a sub-account of the API key's account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key's own account. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TemplatesAPI.TemplatesPost(context.Background()).TemplateToSave(templateToSave).XElasticEmailImpersonateAs(xElasticEmailImpersonateAs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TemplatesAPI.TemplatesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TemplatesPost`: TemplateDetailsApi5Envelope
	fmt.Fprintf(os.Stdout, "Response from `TemplatesAPI.TemplatesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTemplatesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **templateToSave** | [**TemplateToSave**](TemplateToSave.md) | Template definition to create. | 
 **xElasticEmailImpersonateAs** | **string** | Email of a sub-account of the API key&#39;s account. The call then acts on that sub-account, as if made with its own key: for example, an email is sent from the sub-account. Leave it out to act on the key&#39;s own account. | 

### Return type

[**TemplateDetailsApi5Envelope**](TemplateDetailsApi5Envelope.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

