# ListContactChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**List** | [**ListDetails**](ListDetails.md) |  | 
**Contacts** | [**[]ListContactChange**](ListContactChange.md) | One entry for each address given, in the order given; empty when none was given. | 

## Methods

### NewListContactChanges

`func NewListContactChanges(list ListDetails, contacts []ListContactChange, ) *ListContactChanges`

NewListContactChanges instantiates a new ListContactChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListContactChangesWithDefaults

`func NewListContactChangesWithDefaults() *ListContactChanges`

NewListContactChangesWithDefaults instantiates a new ListContactChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetList

`func (o *ListContactChanges) GetList() ListDetails`

GetList returns the List field if non-nil, zero value otherwise.

### GetListOk

`func (o *ListContactChanges) GetListOk() (*ListDetails, bool)`

GetListOk returns a tuple with the List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetList

`func (o *ListContactChanges) SetList(v ListDetails)`

SetList sets List field to given value.


### GetContacts

`func (o *ListContactChanges) GetContacts() []ListContactChange`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ListContactChanges) GetContactsOk() (*[]ListContactChange, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ListContactChanges) SetContacts(v []ListContactChange)`

SetContacts sets Contacts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


