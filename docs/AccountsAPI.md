# \AccountsAPI

All URIs are relative to *https://api.elasticemail.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AccountsGet**](AccountsAPI.md#AccountsGet) | **Get** /accounts | Load Available Accounts



## AccountsGet

> []AccountSummary AccountsGet(ctx).Limit(limit).Offset(offset).Execute()

Load Available Accounts



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/elasticemail/elasticemail-go/v4"
)

func main() {
	limit := int32(56) // int32 | Maximum number of accounts to return. Use 0 to return all accounts. Must not be negative. (optional)
	offset := int32(56) // int32 | Number of accounts to skip. Must not be negative. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountsAPI.AccountsGet(context.Background()).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountsAPI.AccountsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AccountsGet`: []AccountSummary
	fmt.Fprintf(os.Stdout, "Response from `AccountsAPI.AccountsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAccountsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Maximum number of accounts to return. Use 0 to return all accounts. Must not be negative. | 
 **offset** | **int32** | Number of accounts to skip. Must not be negative. | 

### Return type

[**[]AccountSummary**](AccountSummary.md)

### Authorization

[apikey](../README.md#apikey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

