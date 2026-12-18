# ContactDeletions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contacts** | [**[]ContactDeletion**](ContactDeletion.md) | One entry for each address given, in the order given. | 

## Methods

### NewContactDeletions

`func NewContactDeletions(contacts []ContactDeletion, ) *ContactDeletions`

NewContactDeletions instantiates a new ContactDeletions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactDeletionsWithDefaults

`func NewContactDeletionsWithDefaults() *ContactDeletions`

NewContactDeletionsWithDefaults instantiates a new ContactDeletions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContacts

`func (o *ContactDeletions) GetContacts() []ContactDeletion`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ContactDeletions) GetContactsOk() (*[]ContactDeletion, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ContactDeletions) SetContacts(v []ContactDeletion)`

SetContacts sets Contacts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


