# EmailSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequiresEmailCredits** | **bool** | Whether the subaccount requires email credits to send. | 
**MonthlyRefillCredits** | **int32** | Credits refilled each month. | 
**DailySendLimit** | **int32** | Maximum messages sent per day. | 
**EmailSizeLimit** | **int32** | Maximum email size in megabytes. | 
**MaxContacts** | **int32** | Maximum contacts, or zero to use the parent&#39;s limit. | 
**EnablePrivateIPPurchase** | **bool** | Whether the subaccount may purchase a private IP. | 
**PoolName** | **string** | The sending pool name. | 
**ValidSenderDomainOnly** | Pointer to **NullableBool** | Whether sending requires a verified sender domain. | [optional] 

## Methods

### NewEmailSettings

`func NewEmailSettings(requiresEmailCredits bool, monthlyRefillCredits int32, dailySendLimit int32, emailSizeLimit int32, maxContacts int32, enablePrivateIPPurchase bool, poolName string, ) *EmailSettings`

NewEmailSettings instantiates a new EmailSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailSettingsWithDefaults

`func NewEmailSettingsWithDefaults() *EmailSettings`

NewEmailSettingsWithDefaults instantiates a new EmailSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequiresEmailCredits

`func (o *EmailSettings) GetRequiresEmailCredits() bool`

GetRequiresEmailCredits returns the RequiresEmailCredits field if non-nil, zero value otherwise.

### GetRequiresEmailCreditsOk

`func (o *EmailSettings) GetRequiresEmailCreditsOk() (*bool, bool)`

GetRequiresEmailCreditsOk returns a tuple with the RequiresEmailCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresEmailCredits

`func (o *EmailSettings) SetRequiresEmailCredits(v bool)`

SetRequiresEmailCredits sets RequiresEmailCredits field to given value.


### GetMonthlyRefillCredits

`func (o *EmailSettings) GetMonthlyRefillCredits() int32`

GetMonthlyRefillCredits returns the MonthlyRefillCredits field if non-nil, zero value otherwise.

### GetMonthlyRefillCreditsOk

`func (o *EmailSettings) GetMonthlyRefillCreditsOk() (*int32, bool)`

GetMonthlyRefillCreditsOk returns a tuple with the MonthlyRefillCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyRefillCredits

`func (o *EmailSettings) SetMonthlyRefillCredits(v int32)`

SetMonthlyRefillCredits sets MonthlyRefillCredits field to given value.


### GetDailySendLimit

`func (o *EmailSettings) GetDailySendLimit() int32`

GetDailySendLimit returns the DailySendLimit field if non-nil, zero value otherwise.

### GetDailySendLimitOk

`func (o *EmailSettings) GetDailySendLimitOk() (*int32, bool)`

GetDailySendLimitOk returns a tuple with the DailySendLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDailySendLimit

`func (o *EmailSettings) SetDailySendLimit(v int32)`

SetDailySendLimit sets DailySendLimit field to given value.


### GetEmailSizeLimit

`func (o *EmailSettings) GetEmailSizeLimit() int32`

GetEmailSizeLimit returns the EmailSizeLimit field if non-nil, zero value otherwise.

### GetEmailSizeLimitOk

`func (o *EmailSettings) GetEmailSizeLimitOk() (*int32, bool)`

GetEmailSizeLimitOk returns a tuple with the EmailSizeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailSizeLimit

`func (o *EmailSettings) SetEmailSizeLimit(v int32)`

SetEmailSizeLimit sets EmailSizeLimit field to given value.


### GetMaxContacts

`func (o *EmailSettings) GetMaxContacts() int32`

GetMaxContacts returns the MaxContacts field if non-nil, zero value otherwise.

### GetMaxContactsOk

`func (o *EmailSettings) GetMaxContactsOk() (*int32, bool)`

GetMaxContactsOk returns a tuple with the MaxContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxContacts

`func (o *EmailSettings) SetMaxContacts(v int32)`

SetMaxContacts sets MaxContacts field to given value.


### GetEnablePrivateIPPurchase

`func (o *EmailSettings) GetEnablePrivateIPPurchase() bool`

GetEnablePrivateIPPurchase returns the EnablePrivateIPPurchase field if non-nil, zero value otherwise.

### GetEnablePrivateIPPurchaseOk

`func (o *EmailSettings) GetEnablePrivateIPPurchaseOk() (*bool, bool)`

GetEnablePrivateIPPurchaseOk returns a tuple with the EnablePrivateIPPurchase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnablePrivateIPPurchase

`func (o *EmailSettings) SetEnablePrivateIPPurchase(v bool)`

SetEnablePrivateIPPurchase sets EnablePrivateIPPurchase field to given value.


### GetPoolName

`func (o *EmailSettings) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *EmailSettings) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *EmailSettings) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.


### GetValidSenderDomainOnly

`func (o *EmailSettings) GetValidSenderDomainOnly() bool`

GetValidSenderDomainOnly returns the ValidSenderDomainOnly field if non-nil, zero value otherwise.

### GetValidSenderDomainOnlyOk

`func (o *EmailSettings) GetValidSenderDomainOnlyOk() (*bool, bool)`

GetValidSenderDomainOnlyOk returns a tuple with the ValidSenderDomainOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidSenderDomainOnly

`func (o *EmailSettings) SetValidSenderDomainOnly(v bool)`

SetValidSenderDomainOnly sets ValidSenderDomainOnly field to given value.

### HasValidSenderDomainOnly

`func (o *EmailSettings) HasValidSenderDomainOnly() bool`

HasValidSenderDomainOnly returns a boolean if a field has been set.

### SetValidSenderDomainOnlyNil

`func (o *EmailSettings) SetValidSenderDomainOnlyNil(b bool)`

 SetValidSenderDomainOnlyNil sets the value for ValidSenderDomainOnly to be an explicit nil

### UnsetValidSenderDomainOnly
`func (o *EmailSettings) UnsetValidSenderDomainOnly()`

UnsetValidSenderDomainOnly ensures that no value is present for ValidSenderDomainOnly, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


