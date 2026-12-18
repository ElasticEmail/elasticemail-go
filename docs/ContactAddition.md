# ContactAddition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The email address, as stored. | 
**Outcome** | [**ContactAddOutcome**](ContactAddOutcome.md) |  | 
**Contact** | [**ContactDetails**](ContactDetails.md) |  | 

## Methods

### NewContactAddition

`func NewContactAddition(email string, outcome ContactAddOutcome, contact ContactDetails, ) *ContactAddition`

NewContactAddition instantiates a new ContactAddition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactAdditionWithDefaults

`func NewContactAdditionWithDefaults() *ContactAddition`

NewContactAdditionWithDefaults instantiates a new ContactAddition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ContactAddition) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ContactAddition) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ContactAddition) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetOutcome

`func (o *ContactAddition) GetOutcome() ContactAddOutcome`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *ContactAddition) GetOutcomeOk() (*ContactAddOutcome, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *ContactAddition) SetOutcome(v ContactAddOutcome)`

SetOutcome sets Outcome field to given value.


### GetContact

`func (o *ContactAddition) GetContact() ContactDetails`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ContactAddition) GetContactOk() (*ContactDetails, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ContactAddition) SetContact(v ContactDetails)`

SetContact sets Contact field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


