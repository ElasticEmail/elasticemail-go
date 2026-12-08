# UsageDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reputation** | Pointer to **float64** | Numeric reputation | [optional] 
**TotalEmailsSent** | Pointer to **int64** | Amount of emails sent from this Account | [optional] 
**MonthlyEmailsSent** | Pointer to **NullableInt64** | Amount of emails sent from this Account | [optional] 
**VerifiedEmails** | Pointer to **NullableInt32** |  | [optional] 
**VerificationLimit** | Pointer to **NullableInt32** |  | [optional] 

## Methods

### NewUsageDetails

`func NewUsageDetails() *UsageDetails`

NewUsageDetails instantiates a new UsageDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageDetailsWithDefaults

`func NewUsageDetailsWithDefaults() *UsageDetails`

NewUsageDetailsWithDefaults instantiates a new UsageDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReputation

`func (o *UsageDetails) GetReputation() float64`

GetReputation returns the Reputation field if non-nil, zero value otherwise.

### GetReputationOk

`func (o *UsageDetails) GetReputationOk() (*float64, bool)`

GetReputationOk returns a tuple with the Reputation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReputation

`func (o *UsageDetails) SetReputation(v float64)`

SetReputation sets Reputation field to given value.

### HasReputation

`func (o *UsageDetails) HasReputation() bool`

HasReputation returns a boolean if a field has been set.

### GetTotalEmailsSent

`func (o *UsageDetails) GetTotalEmailsSent() int64`

GetTotalEmailsSent returns the TotalEmailsSent field if non-nil, zero value otherwise.

### GetTotalEmailsSentOk

`func (o *UsageDetails) GetTotalEmailsSentOk() (*int64, bool)`

GetTotalEmailsSentOk returns a tuple with the TotalEmailsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalEmailsSent

`func (o *UsageDetails) SetTotalEmailsSent(v int64)`

SetTotalEmailsSent sets TotalEmailsSent field to given value.

### HasTotalEmailsSent

`func (o *UsageDetails) HasTotalEmailsSent() bool`

HasTotalEmailsSent returns a boolean if a field has been set.

### GetMonthlyEmailsSent

`func (o *UsageDetails) GetMonthlyEmailsSent() int64`

GetMonthlyEmailsSent returns the MonthlyEmailsSent field if non-nil, zero value otherwise.

### GetMonthlyEmailsSentOk

`func (o *UsageDetails) GetMonthlyEmailsSentOk() (*int64, bool)`

GetMonthlyEmailsSentOk returns a tuple with the MonthlyEmailsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyEmailsSent

`func (o *UsageDetails) SetMonthlyEmailsSent(v int64)`

SetMonthlyEmailsSent sets MonthlyEmailsSent field to given value.

### HasMonthlyEmailsSent

`func (o *UsageDetails) HasMonthlyEmailsSent() bool`

HasMonthlyEmailsSent returns a boolean if a field has been set.

### SetMonthlyEmailsSentNil

`func (o *UsageDetails) SetMonthlyEmailsSentNil(b bool)`

 SetMonthlyEmailsSentNil sets the value for MonthlyEmailsSent to be an explicit nil

### UnsetMonthlyEmailsSent
`func (o *UsageDetails) UnsetMonthlyEmailsSent()`

UnsetMonthlyEmailsSent ensures that no value is present for MonthlyEmailsSent, not even an explicit nil
### GetVerifiedEmails

`func (o *UsageDetails) GetVerifiedEmails() int32`

GetVerifiedEmails returns the VerifiedEmails field if non-nil, zero value otherwise.

### GetVerifiedEmailsOk

`func (o *UsageDetails) GetVerifiedEmailsOk() (*int32, bool)`

GetVerifiedEmailsOk returns a tuple with the VerifiedEmails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedEmails

`func (o *UsageDetails) SetVerifiedEmails(v int32)`

SetVerifiedEmails sets VerifiedEmails field to given value.

### HasVerifiedEmails

`func (o *UsageDetails) HasVerifiedEmails() bool`

HasVerifiedEmails returns a boolean if a field has been set.

### SetVerifiedEmailsNil

`func (o *UsageDetails) SetVerifiedEmailsNil(b bool)`

 SetVerifiedEmailsNil sets the value for VerifiedEmails to be an explicit nil

### UnsetVerifiedEmails
`func (o *UsageDetails) UnsetVerifiedEmails()`

UnsetVerifiedEmails ensures that no value is present for VerifiedEmails, not even an explicit nil
### GetVerificationLimit

`func (o *UsageDetails) GetVerificationLimit() int32`

GetVerificationLimit returns the VerificationLimit field if non-nil, zero value otherwise.

### GetVerificationLimitOk

`func (o *UsageDetails) GetVerificationLimitOk() (*int32, bool)`

GetVerificationLimitOk returns a tuple with the VerificationLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationLimit

`func (o *UsageDetails) SetVerificationLimit(v int32)`

SetVerificationLimit sets VerificationLimit field to given value.

### HasVerificationLimit

`func (o *UsageDetails) HasVerificationLimit() bool`

HasVerificationLimit returns a boolean if a field has been set.

### SetVerificationLimitNil

`func (o *UsageDetails) SetVerificationLimitNil(b bool)`

 SetVerificationLimitNil sets the value for VerificationLimit to be an explicit nil

### UnsetVerificationLimit
`func (o *UsageDetails) UnsetVerificationLimit()`

UnsetVerificationLimit ensures that no value is present for VerificationLimit, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


