# ListContactChange

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The address, as given. | 
**Outcome** | [**ListContactOutcome**](ListContactOutcome.md) |  | 

## Methods

### NewListContactChange

`func NewListContactChange(email string, outcome ListContactOutcome, ) *ListContactChange`

NewListContactChange instantiates a new ListContactChange object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListContactChangeWithDefaults

`func NewListContactChangeWithDefaults() *ListContactChange`

NewListContactChangeWithDefaults instantiates a new ListContactChange object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ListContactChange) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ListContactChange) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ListContactChange) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetOutcome

`func (o *ListContactChange) GetOutcome() ListContactOutcome`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *ListContactChange) GetOutcomeOk() (*ListContactOutcome, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *ListContactChange) SetOutcome(v ListContactOutcome)`

SetOutcome sets Outcome field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


