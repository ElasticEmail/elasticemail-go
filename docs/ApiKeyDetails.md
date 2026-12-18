# ApiKeyDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name of the key, unique on the account, used in its path. | 
**AccessLevels** | [**[]AccessLevel**](AccessLevel.md) | Access levels the key holds. An operation the key calls is refused with forbidden unless the key holds the access level the operation names in x-access-level. | 
**CreatedAt** | **time.Time** | When the key was created. | 
**LastUsedAt** | Pointer to **NullableTime** | When the key was last used, when it has been. | [optional] 
**ExpiresAt** | Pointer to **NullableTime** | When the key stops working, when it was given an expiry. A key without one works until it is deleted. | [optional] 
**AllowedIpRanges** | **[]string** | IP addresses and ranges (single address, CIDR or a-b range) the key can be used from. Empty when it can be used from any address. | 

## Methods

### NewApiKeyDetails

`func NewApiKeyDetails(name string, accessLevels []AccessLevel, createdAt time.Time, allowedIpRanges []string, ) *ApiKeyDetails`

NewApiKeyDetails instantiates a new ApiKeyDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiKeyDetailsWithDefaults

`func NewApiKeyDetailsWithDefaults() *ApiKeyDetails`

NewApiKeyDetailsWithDefaults instantiates a new ApiKeyDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiKeyDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiKeyDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiKeyDetails) SetName(v string)`

SetName sets Name field to given value.


### GetAccessLevels

`func (o *ApiKeyDetails) GetAccessLevels() []AccessLevel`

GetAccessLevels returns the AccessLevels field if non-nil, zero value otherwise.

### GetAccessLevelsOk

`func (o *ApiKeyDetails) GetAccessLevelsOk() (*[]AccessLevel, bool)`

GetAccessLevelsOk returns a tuple with the AccessLevels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessLevels

`func (o *ApiKeyDetails) SetAccessLevels(v []AccessLevel)`

SetAccessLevels sets AccessLevels field to given value.


### GetCreatedAt

`func (o *ApiKeyDetails) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ApiKeyDetails) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ApiKeyDetails) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetLastUsedAt

`func (o *ApiKeyDetails) GetLastUsedAt() time.Time`

GetLastUsedAt returns the LastUsedAt field if non-nil, zero value otherwise.

### GetLastUsedAtOk

`func (o *ApiKeyDetails) GetLastUsedAtOk() (*time.Time, bool)`

GetLastUsedAtOk returns a tuple with the LastUsedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUsedAt

`func (o *ApiKeyDetails) SetLastUsedAt(v time.Time)`

SetLastUsedAt sets LastUsedAt field to given value.

### HasLastUsedAt

`func (o *ApiKeyDetails) HasLastUsedAt() bool`

HasLastUsedAt returns a boolean if a field has been set.

### SetLastUsedAtNil

`func (o *ApiKeyDetails) SetLastUsedAtNil(b bool)`

 SetLastUsedAtNil sets the value for LastUsedAt to be an explicit nil

### UnsetLastUsedAt
`func (o *ApiKeyDetails) UnsetLastUsedAt()`

UnsetLastUsedAt ensures that no value is present for LastUsedAt, not even an explicit nil
### GetExpiresAt

`func (o *ApiKeyDetails) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ApiKeyDetails) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ApiKeyDetails) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *ApiKeyDetails) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *ApiKeyDetails) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ApiKeyDetails) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetAllowedIpRanges

`func (o *ApiKeyDetails) GetAllowedIpRanges() []string`

GetAllowedIpRanges returns the AllowedIpRanges field if non-nil, zero value otherwise.

### GetAllowedIpRangesOk

`func (o *ApiKeyDetails) GetAllowedIpRangesOk() (*[]string, bool)`

GetAllowedIpRangesOk returns a tuple with the AllowedIpRanges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedIpRanges

`func (o *ApiKeyDetails) SetAllowedIpRanges(v []string)`

SetAllowedIpRanges sets AllowedIpRanges field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


