# ContactAdditions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contacts** | [**[]ContactAddition**](ContactAddition.md) | One entry for each contact given, in the order given. | 

## Methods

### NewContactAdditions

`func NewContactAdditions(contacts []ContactAddition, ) *ContactAdditions`

NewContactAdditions instantiates a new ContactAdditions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactAdditionsWithDefaults

`func NewContactAdditionsWithDefaults() *ContactAdditions`

NewContactAdditionsWithDefaults instantiates a new ContactAdditions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContacts

`func (o *ContactAdditions) GetContacts() []ContactAddition`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ContactAdditions) GetContactsOk() (*[]ContactAddition, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ContactAdditions) SetContacts(v []ContactAddition)`

SetContacts sets Contacts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


