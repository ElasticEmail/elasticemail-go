# ContactsToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contacts** | [**[]ContactToAdd**](ContactToAdd.md) | The contacts, at most 1,000, each with its own email address. | 
**ListNames** | Pointer to **[]string** | Exact names of existing lists to add every contact to. Leave out to add the contacts to no list. | [optional] 

## Methods

### NewContactsToAdd

`func NewContactsToAdd(contacts []ContactToAdd, ) *ContactsToAdd`

NewContactsToAdd instantiates a new ContactsToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactsToAddWithDefaults

`func NewContactsToAddWithDefaults() *ContactsToAdd`

NewContactsToAddWithDefaults instantiates a new ContactsToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContacts

`func (o *ContactsToAdd) GetContacts() []ContactToAdd`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ContactsToAdd) GetContactsOk() (*[]ContactToAdd, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ContactsToAdd) SetContacts(v []ContactToAdd)`

SetContacts sets Contacts field to given value.


### GetListNames

`func (o *ContactsToAdd) GetListNames() []string`

GetListNames returns the ListNames field if non-nil, zero value otherwise.

### GetListNamesOk

`func (o *ContactsToAdd) GetListNamesOk() (*[]string, bool)`

GetListNamesOk returns a tuple with the ListNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListNames

`func (o *ContactsToAdd) SetListNames(v []string)`

SetListNames sets ListNames field to given value.

### HasListNames

`func (o *ContactsToAdd) HasListNames() bool`

HasListNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


