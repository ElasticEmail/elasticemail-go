# IdentityDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PublicAccountID** | Pointer to **string** | Public key for limited access to your Account such as contact/add so you can use it safely on public websites. | [optional] 
**IsSub** | Pointer to **bool** | True, if Account is a Sub-Account. Otherwise, false | [optional] 
**IsUser** | Pointer to **bool** |  | [optional] 
**SubAccountsCount** | Pointer to **NullableInt64** | The number of Sub-Accounts this Account has. | [optional] 
**StatusNumber** | Pointer to **int32** | Number of status: 1 - Active | [optional] 
**StatusFormatted** | Pointer to **string** | Account status: Active | [optional] 
**DateCreated** | Pointer to **time.Time** | Creation date. | [optional] 

## Methods

### NewIdentityDetails

`func NewIdentityDetails() *IdentityDetails`

NewIdentityDetails instantiates a new IdentityDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIdentityDetailsWithDefaults

`func NewIdentityDetailsWithDefaults() *IdentityDetails`

NewIdentityDetailsWithDefaults instantiates a new IdentityDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPublicAccountID

`func (o *IdentityDetails) GetPublicAccountID() string`

GetPublicAccountID returns the PublicAccountID field if non-nil, zero value otherwise.

### GetPublicAccountIDOk

`func (o *IdentityDetails) GetPublicAccountIDOk() (*string, bool)`

GetPublicAccountIDOk returns a tuple with the PublicAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAccountID

`func (o *IdentityDetails) SetPublicAccountID(v string)`

SetPublicAccountID sets PublicAccountID field to given value.

### HasPublicAccountID

`func (o *IdentityDetails) HasPublicAccountID() bool`

HasPublicAccountID returns a boolean if a field has been set.

### GetIsSub

`func (o *IdentityDetails) GetIsSub() bool`

GetIsSub returns the IsSub field if non-nil, zero value otherwise.

### GetIsSubOk

`func (o *IdentityDetails) GetIsSubOk() (*bool, bool)`

GetIsSubOk returns a tuple with the IsSub field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSub

`func (o *IdentityDetails) SetIsSub(v bool)`

SetIsSub sets IsSub field to given value.

### HasIsSub

`func (o *IdentityDetails) HasIsSub() bool`

HasIsSub returns a boolean if a field has been set.

### GetIsUser

`func (o *IdentityDetails) GetIsUser() bool`

GetIsUser returns the IsUser field if non-nil, zero value otherwise.

### GetIsUserOk

`func (o *IdentityDetails) GetIsUserOk() (*bool, bool)`

GetIsUserOk returns a tuple with the IsUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsUser

`func (o *IdentityDetails) SetIsUser(v bool)`

SetIsUser sets IsUser field to given value.

### HasIsUser

`func (o *IdentityDetails) HasIsUser() bool`

HasIsUser returns a boolean if a field has been set.

### GetSubAccountsCount

`func (o *IdentityDetails) GetSubAccountsCount() int64`

GetSubAccountsCount returns the SubAccountsCount field if non-nil, zero value otherwise.

### GetSubAccountsCountOk

`func (o *IdentityDetails) GetSubAccountsCountOk() (*int64, bool)`

GetSubAccountsCountOk returns a tuple with the SubAccountsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubAccountsCount

`func (o *IdentityDetails) SetSubAccountsCount(v int64)`

SetSubAccountsCount sets SubAccountsCount field to given value.

### HasSubAccountsCount

`func (o *IdentityDetails) HasSubAccountsCount() bool`

HasSubAccountsCount returns a boolean if a field has been set.

### SetSubAccountsCountNil

`func (o *IdentityDetails) SetSubAccountsCountNil(b bool)`

 SetSubAccountsCountNil sets the value for SubAccountsCount to be an explicit nil

### UnsetSubAccountsCount
`func (o *IdentityDetails) UnsetSubAccountsCount()`

UnsetSubAccountsCount ensures that no value is present for SubAccountsCount, not even an explicit nil
### GetStatusNumber

`func (o *IdentityDetails) GetStatusNumber() int32`

GetStatusNumber returns the StatusNumber field if non-nil, zero value otherwise.

### GetStatusNumberOk

`func (o *IdentityDetails) GetStatusNumberOk() (*int32, bool)`

GetStatusNumberOk returns a tuple with the StatusNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusNumber

`func (o *IdentityDetails) SetStatusNumber(v int32)`

SetStatusNumber sets StatusNumber field to given value.

### HasStatusNumber

`func (o *IdentityDetails) HasStatusNumber() bool`

HasStatusNumber returns a boolean if a field has been set.

### GetStatusFormatted

`func (o *IdentityDetails) GetStatusFormatted() string`

GetStatusFormatted returns the StatusFormatted field if non-nil, zero value otherwise.

### GetStatusFormattedOk

`func (o *IdentityDetails) GetStatusFormattedOk() (*string, bool)`

GetStatusFormattedOk returns a tuple with the StatusFormatted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusFormatted

`func (o *IdentityDetails) SetStatusFormatted(v string)`

SetStatusFormatted sets StatusFormatted field to given value.

### HasStatusFormatted

`func (o *IdentityDetails) HasStatusFormatted() bool`

HasStatusFormatted returns a boolean if a field has been set.

### GetDateCreated

`func (o *IdentityDetails) GetDateCreated() time.Time`

GetDateCreated returns the DateCreated field if non-nil, zero value otherwise.

### GetDateCreatedOk

`func (o *IdentityDetails) GetDateCreatedOk() (*time.Time, bool)`

GetDateCreatedOk returns a tuple with the DateCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateCreated

`func (o *IdentityDetails) SetDateCreated(v time.Time)`

SetDateCreated sets DateCreated field to given value.

### HasDateCreated

`func (o *IdentityDetails) HasDateCreated() bool`

HasDateCreated returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


