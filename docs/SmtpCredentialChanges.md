# SmtpCredentialChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New SMTP username, a valid email address no credential anywhere on Elastic Email uses yet. SMTP clients must be reconfigured with it. Left out or null keeps the current one. | [optional] 
**ExpiresAt** | Pointer to **NullableTime** | New expiry, in UTC, in the future. Left out or null keeps the current one; use RemoveExpiry to remove it. | [optional] 
**RemoveExpiry** | Pointer to **NullableBool** | True to remove the expiry, so the credential works until it is deleted. Cannot be combined with ExpiresAt. | [optional] 
**AllowedIpRanges** | Pointer to **[]string** | IP addresses and ranges the credential can be used from from now on, replacing the current ones. An empty list lets it be used from any address; left out or null keeps the current ones. | [optional] 

## Methods

### NewSmtpCredentialChanges

`func NewSmtpCredentialChanges() *SmtpCredentialChanges`

NewSmtpCredentialChanges instantiates a new SmtpCredentialChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmtpCredentialChangesWithDefaults

`func NewSmtpCredentialChangesWithDefaults() *SmtpCredentialChanges`

NewSmtpCredentialChangesWithDefaults instantiates a new SmtpCredentialChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SmtpCredentialChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SmtpCredentialChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SmtpCredentialChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SmtpCredentialChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetExpiresAt

`func (o *SmtpCredentialChanges) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *SmtpCredentialChanges) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *SmtpCredentialChanges) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *SmtpCredentialChanges) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *SmtpCredentialChanges) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *SmtpCredentialChanges) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetRemoveExpiry

`func (o *SmtpCredentialChanges) GetRemoveExpiry() bool`

GetRemoveExpiry returns the RemoveExpiry field if non-nil, zero value otherwise.

### GetRemoveExpiryOk

`func (o *SmtpCredentialChanges) GetRemoveExpiryOk() (*bool, bool)`

GetRemoveExpiryOk returns a tuple with the RemoveExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveExpiry

`func (o *SmtpCredentialChanges) SetRemoveExpiry(v bool)`

SetRemoveExpiry sets RemoveExpiry field to given value.

### HasRemoveExpiry

`func (o *SmtpCredentialChanges) HasRemoveExpiry() bool`

HasRemoveExpiry returns a boolean if a field has been set.

### SetRemoveExpiryNil

`func (o *SmtpCredentialChanges) SetRemoveExpiryNil(b bool)`

 SetRemoveExpiryNil sets the value for RemoveExpiry to be an explicit nil

### UnsetRemoveExpiry
`func (o *SmtpCredentialChanges) UnsetRemoveExpiry()`

UnsetRemoveExpiry ensures that no value is present for RemoveExpiry, not even an explicit nil
### GetAllowedIpRanges

`func (o *SmtpCredentialChanges) GetAllowedIpRanges() []string`

GetAllowedIpRanges returns the AllowedIpRanges field if non-nil, zero value otherwise.

### GetAllowedIpRangesOk

`func (o *SmtpCredentialChanges) GetAllowedIpRangesOk() (*[]string, bool)`

GetAllowedIpRangesOk returns a tuple with the AllowedIpRanges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedIpRanges

`func (o *SmtpCredentialChanges) SetAllowedIpRanges(v []string)`

SetAllowedIpRanges sets AllowedIpRanges field to given value.

### HasAllowedIpRanges

`func (o *SmtpCredentialChanges) HasAllowedIpRanges() bool`

HasAllowedIpRanges returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


