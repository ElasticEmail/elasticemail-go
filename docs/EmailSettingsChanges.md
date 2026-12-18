# EmailSettingsChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequiresEmailCredits** | Pointer to **NullableBool** | Whether the subaccount requires email credits to send. | [optional] 
**MonthlyRefillCredits** | Pointer to **NullableInt32** | Credits refilled each month. | [optional] 
**DailySendLimit** | Pointer to **NullableInt32** | Maximum messages sent per day. | [optional] 
**EmailSizeLimit** | Pointer to **NullableInt32** | Maximum email size in megabytes, from 1 to the parent&#39;s limit; an existing value may be retained. | [optional] 
**MaxContacts** | Pointer to **NullableInt32** | Maximum contacts, or zero to use the parent&#39;s limit. | [optional] 
**EnablePrivateIPPurchase** | Pointer to **NullableBool** | Whether the subaccount may purchase a private IP. | [optional] 
**PoolName** | Pointer to **string** | The sending pool name. | [optional] 
**ValidSenderDomainOnly** | Pointer to **NullableBool** | Whether sending requires a verified sender domain. | [optional] 

## Methods

### NewEmailSettingsChanges

`func NewEmailSettingsChanges() *EmailSettingsChanges`

NewEmailSettingsChanges instantiates a new EmailSettingsChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailSettingsChangesWithDefaults

`func NewEmailSettingsChangesWithDefaults() *EmailSettingsChanges`

NewEmailSettingsChangesWithDefaults instantiates a new EmailSettingsChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequiresEmailCredits

`func (o *EmailSettingsChanges) GetRequiresEmailCredits() bool`

GetRequiresEmailCredits returns the RequiresEmailCredits field if non-nil, zero value otherwise.

### GetRequiresEmailCreditsOk

`func (o *EmailSettingsChanges) GetRequiresEmailCreditsOk() (*bool, bool)`

GetRequiresEmailCreditsOk returns a tuple with the RequiresEmailCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresEmailCredits

`func (o *EmailSettingsChanges) SetRequiresEmailCredits(v bool)`

SetRequiresEmailCredits sets RequiresEmailCredits field to given value.

### HasRequiresEmailCredits

`func (o *EmailSettingsChanges) HasRequiresEmailCredits() bool`

HasRequiresEmailCredits returns a boolean if a field has been set.

### SetRequiresEmailCreditsNil

`func (o *EmailSettingsChanges) SetRequiresEmailCreditsNil(b bool)`

 SetRequiresEmailCreditsNil sets the value for RequiresEmailCredits to be an explicit nil

### UnsetRequiresEmailCredits
`func (o *EmailSettingsChanges) UnsetRequiresEmailCredits()`

UnsetRequiresEmailCredits ensures that no value is present for RequiresEmailCredits, not even an explicit nil
### GetMonthlyRefillCredits

`func (o *EmailSettingsChanges) GetMonthlyRefillCredits() int32`

GetMonthlyRefillCredits returns the MonthlyRefillCredits field if non-nil, zero value otherwise.

### GetMonthlyRefillCreditsOk

`func (o *EmailSettingsChanges) GetMonthlyRefillCreditsOk() (*int32, bool)`

GetMonthlyRefillCreditsOk returns a tuple with the MonthlyRefillCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyRefillCredits

`func (o *EmailSettingsChanges) SetMonthlyRefillCredits(v int32)`

SetMonthlyRefillCredits sets MonthlyRefillCredits field to given value.

### HasMonthlyRefillCredits

`func (o *EmailSettingsChanges) HasMonthlyRefillCredits() bool`

HasMonthlyRefillCredits returns a boolean if a field has been set.

### SetMonthlyRefillCreditsNil

`func (o *EmailSettingsChanges) SetMonthlyRefillCreditsNil(b bool)`

 SetMonthlyRefillCreditsNil sets the value for MonthlyRefillCredits to be an explicit nil

### UnsetMonthlyRefillCredits
`func (o *EmailSettingsChanges) UnsetMonthlyRefillCredits()`

UnsetMonthlyRefillCredits ensures that no value is present for MonthlyRefillCredits, not even an explicit nil
### GetDailySendLimit

`func (o *EmailSettingsChanges) GetDailySendLimit() int32`

GetDailySendLimit returns the DailySendLimit field if non-nil, zero value otherwise.

### GetDailySendLimitOk

`func (o *EmailSettingsChanges) GetDailySendLimitOk() (*int32, bool)`

GetDailySendLimitOk returns a tuple with the DailySendLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDailySendLimit

`func (o *EmailSettingsChanges) SetDailySendLimit(v int32)`

SetDailySendLimit sets DailySendLimit field to given value.

### HasDailySendLimit

`func (o *EmailSettingsChanges) HasDailySendLimit() bool`

HasDailySendLimit returns a boolean if a field has been set.

### SetDailySendLimitNil

`func (o *EmailSettingsChanges) SetDailySendLimitNil(b bool)`

 SetDailySendLimitNil sets the value for DailySendLimit to be an explicit nil

### UnsetDailySendLimit
`func (o *EmailSettingsChanges) UnsetDailySendLimit()`

UnsetDailySendLimit ensures that no value is present for DailySendLimit, not even an explicit nil
### GetEmailSizeLimit

`func (o *EmailSettingsChanges) GetEmailSizeLimit() int32`

GetEmailSizeLimit returns the EmailSizeLimit field if non-nil, zero value otherwise.

### GetEmailSizeLimitOk

`func (o *EmailSettingsChanges) GetEmailSizeLimitOk() (*int32, bool)`

GetEmailSizeLimitOk returns a tuple with the EmailSizeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailSizeLimit

`func (o *EmailSettingsChanges) SetEmailSizeLimit(v int32)`

SetEmailSizeLimit sets EmailSizeLimit field to given value.

### HasEmailSizeLimit

`func (o *EmailSettingsChanges) HasEmailSizeLimit() bool`

HasEmailSizeLimit returns a boolean if a field has been set.

### SetEmailSizeLimitNil

`func (o *EmailSettingsChanges) SetEmailSizeLimitNil(b bool)`

 SetEmailSizeLimitNil sets the value for EmailSizeLimit to be an explicit nil

### UnsetEmailSizeLimit
`func (o *EmailSettingsChanges) UnsetEmailSizeLimit()`

UnsetEmailSizeLimit ensures that no value is present for EmailSizeLimit, not even an explicit nil
### GetMaxContacts

`func (o *EmailSettingsChanges) GetMaxContacts() int32`

GetMaxContacts returns the MaxContacts field if non-nil, zero value otherwise.

### GetMaxContactsOk

`func (o *EmailSettingsChanges) GetMaxContactsOk() (*int32, bool)`

GetMaxContactsOk returns a tuple with the MaxContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxContacts

`func (o *EmailSettingsChanges) SetMaxContacts(v int32)`

SetMaxContacts sets MaxContacts field to given value.

### HasMaxContacts

`func (o *EmailSettingsChanges) HasMaxContacts() bool`

HasMaxContacts returns a boolean if a field has been set.

### SetMaxContactsNil

`func (o *EmailSettingsChanges) SetMaxContactsNil(b bool)`

 SetMaxContactsNil sets the value for MaxContacts to be an explicit nil

### UnsetMaxContacts
`func (o *EmailSettingsChanges) UnsetMaxContacts()`

UnsetMaxContacts ensures that no value is present for MaxContacts, not even an explicit nil
### GetEnablePrivateIPPurchase

`func (o *EmailSettingsChanges) GetEnablePrivateIPPurchase() bool`

GetEnablePrivateIPPurchase returns the EnablePrivateIPPurchase field if non-nil, zero value otherwise.

### GetEnablePrivateIPPurchaseOk

`func (o *EmailSettingsChanges) GetEnablePrivateIPPurchaseOk() (*bool, bool)`

GetEnablePrivateIPPurchaseOk returns a tuple with the EnablePrivateIPPurchase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnablePrivateIPPurchase

`func (o *EmailSettingsChanges) SetEnablePrivateIPPurchase(v bool)`

SetEnablePrivateIPPurchase sets EnablePrivateIPPurchase field to given value.

### HasEnablePrivateIPPurchase

`func (o *EmailSettingsChanges) HasEnablePrivateIPPurchase() bool`

HasEnablePrivateIPPurchase returns a boolean if a field has been set.

### SetEnablePrivateIPPurchaseNil

`func (o *EmailSettingsChanges) SetEnablePrivateIPPurchaseNil(b bool)`

 SetEnablePrivateIPPurchaseNil sets the value for EnablePrivateIPPurchase to be an explicit nil

### UnsetEnablePrivateIPPurchase
`func (o *EmailSettingsChanges) UnsetEnablePrivateIPPurchase()`

UnsetEnablePrivateIPPurchase ensures that no value is present for EnablePrivateIPPurchase, not even an explicit nil
### GetPoolName

`func (o *EmailSettingsChanges) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *EmailSettingsChanges) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *EmailSettingsChanges) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.

### HasPoolName

`func (o *EmailSettingsChanges) HasPoolName() bool`

HasPoolName returns a boolean if a field has been set.

### GetValidSenderDomainOnly

`func (o *EmailSettingsChanges) GetValidSenderDomainOnly() bool`

GetValidSenderDomainOnly returns the ValidSenderDomainOnly field if non-nil, zero value otherwise.

### GetValidSenderDomainOnlyOk

`func (o *EmailSettingsChanges) GetValidSenderDomainOnlyOk() (*bool, bool)`

GetValidSenderDomainOnlyOk returns a tuple with the ValidSenderDomainOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidSenderDomainOnly

`func (o *EmailSettingsChanges) SetValidSenderDomainOnly(v bool)`

SetValidSenderDomainOnly sets ValidSenderDomainOnly field to given value.

### HasValidSenderDomainOnly

`func (o *EmailSettingsChanges) HasValidSenderDomainOnly() bool`

HasValidSenderDomainOnly returns a boolean if a field has been set.

### SetValidSenderDomainOnlyNil

`func (o *EmailSettingsChanges) SetValidSenderDomainOnlyNil(b bool)`

 SetValidSenderDomainOnlyNil sets the value for ValidSenderDomainOnly to be an explicit nil

### UnsetValidSenderDomainOnly
`func (o *EmailSettingsChanges) UnsetValidSenderDomainOnly()`

UnsetValidSenderDomainOnly ensures that no value is present for ValidSenderDomainOnly, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


