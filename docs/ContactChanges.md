# ContactChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FirstName** | Pointer to **string** | The contact&#39;s new first name; an empty value clears it. Leave out to keep it. | [optional] 
**LastName** | Pointer to **string** | The contact&#39;s new last name; an empty value clears it. Leave out to keep it. | [optional] 
**CustomFields** | Pointer to [**[]ContactCustomField**](ContactCustomField.md) | New values for some of the account&#39;s custom contact fields; an empty value clears one. Fields left out keep their values, and fields the account does not have are ignored. | [optional] 

## Methods

### NewContactChanges

`func NewContactChanges() *ContactChanges`

NewContactChanges instantiates a new ContactChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactChangesWithDefaults

`func NewContactChangesWithDefaults() *ContactChanges`

NewContactChangesWithDefaults instantiates a new ContactChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFirstName

`func (o *ContactChanges) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *ContactChanges) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *ContactChanges) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *ContactChanges) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *ContactChanges) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *ContactChanges) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *ContactChanges) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *ContactChanges) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetCustomFields

`func (o *ContactChanges) GetCustomFields() []ContactCustomField`

GetCustomFields returns the CustomFields field if non-nil, zero value otherwise.

### GetCustomFieldsOk

`func (o *ContactChanges) GetCustomFieldsOk() (*[]ContactCustomField, bool)`

GetCustomFieldsOk returns a tuple with the CustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomFields

`func (o *ContactChanges) SetCustomFields(v []ContactCustomField)`

SetCustomFields sets CustomFields field to given value.

### HasCustomFields

`func (o *ContactChanges) HasCustomFields() bool`

HasCustomFields returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


