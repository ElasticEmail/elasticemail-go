# EmailVerification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Account** | **string** | Local part of the verified address. | 
**Domain** | **string** | Domain part of the verified address. | 
**Email** | **string** | Full address that was verified. | 
**SuggestedSpelling** | Pointer to **string** | Suggested correction when the address may contain a spelling mistake. | [optional] 
**Disposable** | **bool** | Whether the address has a temporary domain. | 
**Role** | **bool** | Whether the address is a role address, such as info@. | 
**Reason** | **string** | Reasons contributing to the verification result. | 
**DateAdded** | **time.Time** | UTC time at which the verification was recorded. | 
**Result** | [**EmailVerificationStatus**](EmailVerificationStatus.md) |  | 
**PredictedScore** | **float32** | Predicted deliverability score. | 
**PredictedStatus** | [**EmailPredictedVerificationStatus**](EmailPredictedVerificationStatus.md) |  | 

## Methods

### NewEmailVerification

`func NewEmailVerification(account string, domain string, email string, disposable bool, role bool, reason string, dateAdded time.Time, result EmailVerificationStatus, predictedScore float32, predictedStatus EmailPredictedVerificationStatus, ) *EmailVerification`

NewEmailVerification instantiates a new EmailVerification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailVerificationWithDefaults

`func NewEmailVerificationWithDefaults() *EmailVerification`

NewEmailVerificationWithDefaults instantiates a new EmailVerification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccount

`func (o *EmailVerification) GetAccount() string`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *EmailVerification) GetAccountOk() (*string, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *EmailVerification) SetAccount(v string)`

SetAccount sets Account field to given value.


### GetDomain

`func (o *EmailVerification) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *EmailVerification) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *EmailVerification) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetEmail

`func (o *EmailVerification) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *EmailVerification) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *EmailVerification) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetSuggestedSpelling

`func (o *EmailVerification) GetSuggestedSpelling() string`

GetSuggestedSpelling returns the SuggestedSpelling field if non-nil, zero value otherwise.

### GetSuggestedSpellingOk

`func (o *EmailVerification) GetSuggestedSpellingOk() (*string, bool)`

GetSuggestedSpellingOk returns a tuple with the SuggestedSpelling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestedSpelling

`func (o *EmailVerification) SetSuggestedSpelling(v string)`

SetSuggestedSpelling sets SuggestedSpelling field to given value.

### HasSuggestedSpelling

`func (o *EmailVerification) HasSuggestedSpelling() bool`

HasSuggestedSpelling returns a boolean if a field has been set.

### GetDisposable

`func (o *EmailVerification) GetDisposable() bool`

GetDisposable returns the Disposable field if non-nil, zero value otherwise.

### GetDisposableOk

`func (o *EmailVerification) GetDisposableOk() (*bool, bool)`

GetDisposableOk returns a tuple with the Disposable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisposable

`func (o *EmailVerification) SetDisposable(v bool)`

SetDisposable sets Disposable field to given value.


### GetRole

`func (o *EmailVerification) GetRole() bool`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *EmailVerification) GetRoleOk() (*bool, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *EmailVerification) SetRole(v bool)`

SetRole sets Role field to given value.


### GetReason

`func (o *EmailVerification) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *EmailVerification) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *EmailVerification) SetReason(v string)`

SetReason sets Reason field to given value.


### GetDateAdded

`func (o *EmailVerification) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *EmailVerification) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *EmailVerification) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.


### GetResult

`func (o *EmailVerification) GetResult() EmailVerificationStatus`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *EmailVerification) GetResultOk() (*EmailVerificationStatus, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *EmailVerification) SetResult(v EmailVerificationStatus)`

SetResult sets Result field to given value.


### GetPredictedScore

`func (o *EmailVerification) GetPredictedScore() float32`

GetPredictedScore returns the PredictedScore field if non-nil, zero value otherwise.

### GetPredictedScoreOk

`func (o *EmailVerification) GetPredictedScoreOk() (*float32, bool)`

GetPredictedScoreOk returns a tuple with the PredictedScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedScore

`func (o *EmailVerification) SetPredictedScore(v float32)`

SetPredictedScore sets PredictedScore field to given value.


### GetPredictedStatus

`func (o *EmailVerification) GetPredictedStatus() EmailPredictedVerificationStatus`

GetPredictedStatus returns the PredictedStatus field if non-nil, zero value otherwise.

### GetPredictedStatusOk

`func (o *EmailVerification) GetPredictedStatusOk() (*EmailPredictedVerificationStatus, bool)`

GetPredictedStatusOk returns a tuple with the PredictedStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedStatus

`func (o *EmailVerification) SetPredictedStatus(v EmailPredictedVerificationStatus)`

SetPredictedStatus sets PredictedStatus field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


