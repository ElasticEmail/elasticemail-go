# ApiKeyToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name to create the key under, unique among the account&#39;s keys, at most 100 characters and without /, \\, tab or line feed. | 
**AccessLevels** | Pointer to [**[]AccessLevel**](AccessLevel.md) | Access levels to grant. Each must be on the account&#39;s plan and held by the key making this call. SendSmtp cannot be granted to an API key: create an SMTP credential for that. | [optional] 
**Preset** | Pointer to [**ApiKeyPreset**](ApiKeyPreset.md) |  | [optional] 
**ExpiresAt** | Pointer to **NullableTime** | When the key stops working, in UTC; it must be in the future. Left out, the key works until it is deleted. | [optional] 
**AllowedIpRanges** | Pointer to **[]string** | IP addresses and ranges (single address, CIDR or a-b range) the key can be used from. Left out or empty, the key can be used from any address. | [optional] 

## Methods

### NewApiKeyToAdd

`func NewApiKeyToAdd(name string, ) *ApiKeyToAdd`

NewApiKeyToAdd instantiates a new ApiKeyToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiKeyToAddWithDefaults

`func NewApiKeyToAddWithDefaults() *ApiKeyToAdd`

NewApiKeyToAddWithDefaults instantiates a new ApiKeyToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiKeyToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiKeyToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiKeyToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetAccessLevels

`func (o *ApiKeyToAdd) GetAccessLevels() []AccessLevel`

GetAccessLevels returns the AccessLevels field if non-nil, zero value otherwise.

### GetAccessLevelsOk

`func (o *ApiKeyToAdd) GetAccessLevelsOk() (*[]AccessLevel, bool)`

GetAccessLevelsOk returns a tuple with the AccessLevels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessLevels

`func (o *ApiKeyToAdd) SetAccessLevels(v []AccessLevel)`

SetAccessLevels sets AccessLevels field to given value.

### HasAccessLevels

`func (o *ApiKeyToAdd) HasAccessLevels() bool`

HasAccessLevels returns a boolean if a field has been set.

### GetPreset

`func (o *ApiKeyToAdd) GetPreset() ApiKeyPreset`

GetPreset returns the Preset field if non-nil, zero value otherwise.

### GetPresetOk

`func (o *ApiKeyToAdd) GetPresetOk() (*ApiKeyPreset, bool)`

GetPresetOk returns a tuple with the Preset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreset

`func (o *ApiKeyToAdd) SetPreset(v ApiKeyPreset)`

SetPreset sets Preset field to given value.

### HasPreset

`func (o *ApiKeyToAdd) HasPreset() bool`

HasPreset returns a boolean if a field has been set.

### GetExpiresAt

`func (o *ApiKeyToAdd) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ApiKeyToAdd) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ApiKeyToAdd) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *ApiKeyToAdd) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *ApiKeyToAdd) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ApiKeyToAdd) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetAllowedIpRanges

`func (o *ApiKeyToAdd) GetAllowedIpRanges() []string`

GetAllowedIpRanges returns the AllowedIpRanges field if non-nil, zero value otherwise.

### GetAllowedIpRangesOk

`func (o *ApiKeyToAdd) GetAllowedIpRangesOk() (*[]string, bool)`

GetAllowedIpRangesOk returns a tuple with the AllowedIpRanges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedIpRanges

`func (o *ApiKeyToAdd) SetAllowedIpRanges(v []string)`

SetAllowedIpRanges sets AllowedIpRanges field to given value.

### HasAllowedIpRanges

`func (o *ApiKeyToAdd) HasAllowedIpRanges() bool`

HasAllowedIpRanges returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


