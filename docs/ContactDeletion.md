# ContactDeletion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The email address, as given. | 
**Outcome** | [**ContactDeleteOutcome**](ContactDeleteOutcome.md) |  | 

## Methods

### NewContactDeletion

`func NewContactDeletion(email string, outcome ContactDeleteOutcome, ) *ContactDeletion`

NewContactDeletion instantiates a new ContactDeletion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactDeletionWithDefaults

`func NewContactDeletionWithDefaults() *ContactDeletion`

NewContactDeletionWithDefaults instantiates a new ContactDeletion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ContactDeletion) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ContactDeletion) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ContactDeletion) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetOutcome

`func (o *ContactDeletion) GetOutcome() ContactDeleteOutcome`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *ContactDeletion) GetOutcomeOk() (*ContactDeleteOutcome, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *ContactDeletion) SetOutcome(v ContactDeleteOutcome)`

SetOutcome sets Outcome field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


