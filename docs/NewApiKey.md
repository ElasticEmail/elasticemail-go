# NewApiKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | **string** | The key&#39;s secret, sent in the X-Auth-Token header to authenticate. Returned only in this response and never again: store it now. If it is lost, delete the key and create a new one. | 
**ApiKey** | [**ApiKeyDetails**](ApiKeyDetails.md) |  | 

## Methods

### NewNewApiKey

`func NewNewApiKey(token string, apiKey ApiKeyDetails, ) *NewApiKey`

NewNewApiKey instantiates a new NewApiKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewApiKeyWithDefaults

`func NewNewApiKeyWithDefaults() *NewApiKey`

NewNewApiKeyWithDefaults instantiates a new NewApiKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *NewApiKey) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *NewApiKey) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *NewApiKey) SetToken(v string)`

SetToken sets Token field to given value.


### GetApiKey

`func (o *NewApiKey) GetApiKey() ApiKeyDetails`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *NewApiKey) GetApiKeyOk() (*ApiKeyDetails, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *NewApiKey) SetApiKey(v ApiKeyDetails)`

SetApiKey sets ApiKey field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


