# SubaccountDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PublicAccountId** | **string** | The public identifier of the subaccount. | 
**Email** | **string** | The subaccount&#39;s email address. | 
**Status** | [**SubaccountStatus**](SubaccountStatus.md) |  | 
**EmailCredits** | **int32** | The number of email credits available to the subaccount. | 
**TotalEmailsSent** | **int64** | The total number of emails sent by the subaccount. | 
**ContactsCount** | **int32** | The number of contacts stored by the subaccount. | 
**LastActivity** | **time.Time** | The most recent account activity. | 
**Reputation** | **float64** | The subaccount&#39;s reputation score. | 
**EmailSettings** | [**EmailSettings**](EmailSettings.md) |  | 

## Methods

### NewSubaccountDetails

`func NewSubaccountDetails(publicAccountId string, email string, status SubaccountStatus, emailCredits int32, totalEmailsSent int64, contactsCount int32, lastActivity time.Time, reputation float64, emailSettings EmailSettings, ) *SubaccountDetails`

NewSubaccountDetails instantiates a new SubaccountDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubaccountDetailsWithDefaults

`func NewSubaccountDetailsWithDefaults() *SubaccountDetails`

NewSubaccountDetailsWithDefaults instantiates a new SubaccountDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPublicAccountId

`func (o *SubaccountDetails) GetPublicAccountId() string`

GetPublicAccountId returns the PublicAccountId field if non-nil, zero value otherwise.

### GetPublicAccountIdOk

`func (o *SubaccountDetails) GetPublicAccountIdOk() (*string, bool)`

GetPublicAccountIdOk returns a tuple with the PublicAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAccountId

`func (o *SubaccountDetails) SetPublicAccountId(v string)`

SetPublicAccountId sets PublicAccountId field to given value.


### GetEmail

`func (o *SubaccountDetails) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SubaccountDetails) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SubaccountDetails) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetStatus

`func (o *SubaccountDetails) GetStatus() SubaccountStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SubaccountDetails) GetStatusOk() (*SubaccountStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SubaccountDetails) SetStatus(v SubaccountStatus)`

SetStatus sets Status field to given value.


### GetEmailCredits

`func (o *SubaccountDetails) GetEmailCredits() int32`

GetEmailCredits returns the EmailCredits field if non-nil, zero value otherwise.

### GetEmailCreditsOk

`func (o *SubaccountDetails) GetEmailCreditsOk() (*int32, bool)`

GetEmailCreditsOk returns a tuple with the EmailCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailCredits

`func (o *SubaccountDetails) SetEmailCredits(v int32)`

SetEmailCredits sets EmailCredits field to given value.


### GetTotalEmailsSent

`func (o *SubaccountDetails) GetTotalEmailsSent() int64`

GetTotalEmailsSent returns the TotalEmailsSent field if non-nil, zero value otherwise.

### GetTotalEmailsSentOk

`func (o *SubaccountDetails) GetTotalEmailsSentOk() (*int64, bool)`

GetTotalEmailsSentOk returns a tuple with the TotalEmailsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalEmailsSent

`func (o *SubaccountDetails) SetTotalEmailsSent(v int64)`

SetTotalEmailsSent sets TotalEmailsSent field to given value.


### GetContactsCount

`func (o *SubaccountDetails) GetContactsCount() int32`

GetContactsCount returns the ContactsCount field if non-nil, zero value otherwise.

### GetContactsCountOk

`func (o *SubaccountDetails) GetContactsCountOk() (*int32, bool)`

GetContactsCountOk returns a tuple with the ContactsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactsCount

`func (o *SubaccountDetails) SetContactsCount(v int32)`

SetContactsCount sets ContactsCount field to given value.


### GetLastActivity

`func (o *SubaccountDetails) GetLastActivity() time.Time`

GetLastActivity returns the LastActivity field if non-nil, zero value otherwise.

### GetLastActivityOk

`func (o *SubaccountDetails) GetLastActivityOk() (*time.Time, bool)`

GetLastActivityOk returns a tuple with the LastActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActivity

`func (o *SubaccountDetails) SetLastActivity(v time.Time)`

SetLastActivity sets LastActivity field to given value.


### GetReputation

`func (o *SubaccountDetails) GetReputation() float64`

GetReputation returns the Reputation field if non-nil, zero value otherwise.

### GetReputationOk

`func (o *SubaccountDetails) GetReputationOk() (*float64, bool)`

GetReputationOk returns a tuple with the Reputation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReputation

`func (o *SubaccountDetails) SetReputation(v float64)`

SetReputation sets Reputation field to given value.


### GetEmailSettings

`func (o *SubaccountDetails) GetEmailSettings() EmailSettings`

GetEmailSettings returns the EmailSettings field if non-nil, zero value otherwise.

### GetEmailSettingsOk

`func (o *SubaccountDetails) GetEmailSettingsOk() (*EmailSettings, bool)`

GetEmailSettingsOk returns a tuple with the EmailSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailSettings

`func (o *SubaccountDetails) SetEmailSettings(v EmailSettings)`

SetEmailSettings sets EmailSettings field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


