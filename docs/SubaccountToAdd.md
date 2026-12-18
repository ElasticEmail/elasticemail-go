# SubaccountToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The email address for the new subaccount. | 
**Password** | **string** | The initial password for the new subaccount. | 
**SendActivation** | Pointer to **NullableBool** | Whether to send an activation email. Defaults to false. | [optional] 
**EmailSettings** | Pointer to [**EmailSettingsChanges**](EmailSettingsChanges.md) |  | [optional] 

## Methods

### NewSubaccountToAdd

`func NewSubaccountToAdd(email string, password string, ) *SubaccountToAdd`

NewSubaccountToAdd instantiates a new SubaccountToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubaccountToAddWithDefaults

`func NewSubaccountToAddWithDefaults() *SubaccountToAdd`

NewSubaccountToAddWithDefaults instantiates a new SubaccountToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *SubaccountToAdd) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SubaccountToAdd) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SubaccountToAdd) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetPassword

`func (o *SubaccountToAdd) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *SubaccountToAdd) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *SubaccountToAdd) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetSendActivation

`func (o *SubaccountToAdd) GetSendActivation() bool`

GetSendActivation returns the SendActivation field if non-nil, zero value otherwise.

### GetSendActivationOk

`func (o *SubaccountToAdd) GetSendActivationOk() (*bool, bool)`

GetSendActivationOk returns a tuple with the SendActivation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendActivation

`func (o *SubaccountToAdd) SetSendActivation(v bool)`

SetSendActivation sets SendActivation field to given value.

### HasSendActivation

`func (o *SubaccountToAdd) HasSendActivation() bool`

HasSendActivation returns a boolean if a field has been set.

### SetSendActivationNil

`func (o *SubaccountToAdd) SetSendActivationNil(b bool)`

 SetSendActivationNil sets the value for SendActivation to be an explicit nil

### UnsetSendActivation
`func (o *SubaccountToAdd) UnsetSendActivation()`

UnsetSendActivation ensures that no value is present for SendActivation, not even an explicit nil
### GetEmailSettings

`func (o *SubaccountToAdd) GetEmailSettings() EmailSettingsChanges`

GetEmailSettings returns the EmailSettings field if non-nil, zero value otherwise.

### GetEmailSettingsOk

`func (o *SubaccountToAdd) GetEmailSettingsOk() (*EmailSettingsChanges, bool)`

GetEmailSettingsOk returns a tuple with the EmailSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailSettings

`func (o *SubaccountToAdd) SetEmailSettings(v EmailSettingsChanges)`

SetEmailSettings sets EmailSettings field to given value.

### HasEmailSettings

`func (o *SubaccountToAdd) HasEmailSettings() bool`

HasEmailSettings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


