# SubaccountCreated

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Subaccount** | [**SubaccountDetails**](SubaccountDetails.md) |  | 
**ApiKey** | **string** | The API key created for the subaccount. Store it securely. API v5 does not provide an operation to read it again; legacy API operations may still return the same key. | 

## Methods

### NewSubaccountCreated

`func NewSubaccountCreated(subaccount SubaccountDetails, apiKey string, ) *SubaccountCreated`

NewSubaccountCreated instantiates a new SubaccountCreated object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubaccountCreatedWithDefaults

`func NewSubaccountCreatedWithDefaults() *SubaccountCreated`

NewSubaccountCreatedWithDefaults instantiates a new SubaccountCreated object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSubaccount

`func (o *SubaccountCreated) GetSubaccount() SubaccountDetails`

GetSubaccount returns the Subaccount field if non-nil, zero value otherwise.

### GetSubaccountOk

`func (o *SubaccountCreated) GetSubaccountOk() (*SubaccountDetails, bool)`

GetSubaccountOk returns a tuple with the Subaccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubaccount

`func (o *SubaccountCreated) SetSubaccount(v SubaccountDetails)`

SetSubaccount sets Subaccount field to given value.


### GetApiKey

`func (o *SubaccountCreated) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *SubaccountCreated) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *SubaccountCreated) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


