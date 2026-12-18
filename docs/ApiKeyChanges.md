# ApiKeyChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New name, unique among the account&#39;s keys. Left out or null keeps the current one. | [optional] 
**AccessLevels** | Pointer to [**[]AccessLevel**](AccessLevel.md) | Access levels the key holds from now on, replacing the current ones. Left out or null keeps the current ones. Give either AccessLevels or Preset, not both. | [optional] 
**Preset** | Pointer to [**ApiKeyPreset**](ApiKeyPreset.md) |  | [optional] 
**ExpiresAt** | Pointer to **NullableTime** | New expiry, in UTC, in the future. Left out or null keeps the current one; use RemoveExpiry to remove it. | [optional] 
**RemoveExpiry** | Pointer to **NullableBool** | True to remove the expiry, so the key works until it is deleted. Cannot be combined with ExpiresAt. | [optional] 
**AllowedIpRanges** | Pointer to **[]string** | IP addresses and ranges the key can be used from from now on, replacing the current ones. An empty list lets the key be used from any address; left out or null keeps the current ones. | [optional] 

## Methods

### NewApiKeyChanges

`func NewApiKeyChanges() *ApiKeyChanges`

NewApiKeyChanges instantiates a new ApiKeyChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiKeyChangesWithDefaults

`func NewApiKeyChangesWithDefaults() *ApiKeyChanges`

NewApiKeyChangesWithDefaults instantiates a new ApiKeyChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiKeyChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiKeyChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiKeyChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiKeyChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetAccessLevels

`func (o *ApiKeyChanges) GetAccessLevels() []AccessLevel`

GetAccessLevels returns the AccessLevels field if non-nil, zero value otherwise.

### GetAccessLevelsOk

`func (o *ApiKeyChanges) GetAccessLevelsOk() (*[]AccessLevel, bool)`

GetAccessLevelsOk returns a tuple with the AccessLevels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessLevels

`func (o *ApiKeyChanges) SetAccessLevels(v []AccessLevel)`

SetAccessLevels sets AccessLevels field to given value.

### HasAccessLevels

`func (o *ApiKeyChanges) HasAccessLevels() bool`

HasAccessLevels returns a boolean if a field has been set.

### GetPreset

`func (o *ApiKeyChanges) GetPreset() ApiKeyPreset`

GetPreset returns the Preset field if non-nil, zero value otherwise.

### GetPresetOk

`func (o *ApiKeyChanges) GetPresetOk() (*ApiKeyPreset, bool)`

GetPresetOk returns a tuple with the Preset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreset

`func (o *ApiKeyChanges) SetPreset(v ApiKeyPreset)`

SetPreset sets Preset field to given value.

### HasPreset

`func (o *ApiKeyChanges) HasPreset() bool`

HasPreset returns a boolean if a field has been set.

### GetExpiresAt

`func (o *ApiKeyChanges) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ApiKeyChanges) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ApiKeyChanges) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *ApiKeyChanges) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *ApiKeyChanges) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ApiKeyChanges) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetRemoveExpiry

`func (o *ApiKeyChanges) GetRemoveExpiry() bool`

GetRemoveExpiry returns the RemoveExpiry field if non-nil, zero value otherwise.

### GetRemoveExpiryOk

`func (o *ApiKeyChanges) GetRemoveExpiryOk() (*bool, bool)`

GetRemoveExpiryOk returns a tuple with the RemoveExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveExpiry

`func (o *ApiKeyChanges) SetRemoveExpiry(v bool)`

SetRemoveExpiry sets RemoveExpiry field to given value.

### HasRemoveExpiry

`func (o *ApiKeyChanges) HasRemoveExpiry() bool`

HasRemoveExpiry returns a boolean if a field has been set.

### SetRemoveExpiryNil

`func (o *ApiKeyChanges) SetRemoveExpiryNil(b bool)`

 SetRemoveExpiryNil sets the value for RemoveExpiry to be an explicit nil

### UnsetRemoveExpiry
`func (o *ApiKeyChanges) UnsetRemoveExpiry()`

UnsetRemoveExpiry ensures that no value is present for RemoveExpiry, not even an explicit nil
### GetAllowedIpRanges

`func (o *ApiKeyChanges) GetAllowedIpRanges() []string`

GetAllowedIpRanges returns the AllowedIpRanges field if non-nil, zero value otherwise.

### GetAllowedIpRangesOk

`func (o *ApiKeyChanges) GetAllowedIpRangesOk() (*[]string, bool)`

GetAllowedIpRangesOk returns a tuple with the AllowedIpRanges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedIpRanges

`func (o *ApiKeyChanges) SetAllowedIpRanges(v []string)`

SetAllowedIpRanges sets AllowedIpRanges field to given value.

### HasAllowedIpRanges

`func (o *ApiKeyChanges) HasAllowedIpRanges() bool`

HasAllowedIpRanges returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


