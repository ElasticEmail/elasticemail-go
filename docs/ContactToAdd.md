# ContactToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The contact&#39;s email address. | 
**Status** | Pointer to [**ContactStatus**](ContactStatus.md) |  | [optional] 
**FirstName** | Pointer to **string** | The contact&#39;s first name. | [optional] 
**LastName** | Pointer to **string** | The contact&#39;s last name. | [optional] 
**CustomFields** | Pointer to [**[]ContactCustomField**](ContactCustomField.md) | Values for the account&#39;s custom contact fields. Fields the account does not have are ignored. | [optional] 
**Consent** | Pointer to [**ContactConsent**](ContactConsent.md) |  | [optional] 

## Methods

### NewContactToAdd

`func NewContactToAdd(email string, ) *ContactToAdd`

NewContactToAdd instantiates a new ContactToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactToAddWithDefaults

`func NewContactToAddWithDefaults() *ContactToAdd`

NewContactToAddWithDefaults instantiates a new ContactToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ContactToAdd) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ContactToAdd) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ContactToAdd) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetStatus

`func (o *ContactToAdd) GetStatus() ContactStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ContactToAdd) GetStatusOk() (*ContactStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ContactToAdd) SetStatus(v ContactStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ContactToAdd) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetFirstName

`func (o *ContactToAdd) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *ContactToAdd) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *ContactToAdd) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *ContactToAdd) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *ContactToAdd) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *ContactToAdd) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *ContactToAdd) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *ContactToAdd) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetCustomFields

`func (o *ContactToAdd) GetCustomFields() []ContactCustomField`

GetCustomFields returns the CustomFields field if non-nil, zero value otherwise.

### GetCustomFieldsOk

`func (o *ContactToAdd) GetCustomFieldsOk() (*[]ContactCustomField, bool)`

GetCustomFieldsOk returns a tuple with the CustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomFields

`func (o *ContactToAdd) SetCustomFields(v []ContactCustomField)`

SetCustomFields sets CustomFields field to given value.

### HasCustomFields

`func (o *ContactToAdd) HasCustomFields() bool`

HasCustomFields returns a boolean if a field has been set.

### GetConsent

`func (o *ContactToAdd) GetConsent() ContactConsent`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *ContactToAdd) GetConsentOk() (*ContactConsent, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *ContactToAdd) SetConsent(v ContactConsent)`

SetConsent sets Consent field to given value.

### HasConsent

`func (o *ContactToAdd) HasConsent() bool`

HasConsent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


