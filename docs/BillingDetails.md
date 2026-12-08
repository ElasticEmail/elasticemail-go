# BillingDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credit** | Pointer to **float32** | Current credit in Account for Pay as you go plans.  | [optional] 
**EmailCredits** | Pointer to **int32** | Amount of email credits | [optional] 
**PricePerEmail** | Pointer to **float32** | Amount of emails sent from this Account | [optional] 
**AccountPaymentUrl** | Pointer to **string** | URL for making payments. | [optional] 
**AutoCreditStatus** | Pointer to **string** | Status of automatic payments configuration. | [optional] 
**AutoCreditLevel** | Pointer to **float32** | When AutoCreditStatus is Enabled, the credit level that triggers the credit to be recharged. | [optional] 
**AutoCreditAmount** | Pointer to **float32** | When AutoCreditStatus is Enabled, the amount of credit to be recharged. | [optional] 

## Methods

### NewBillingDetails

`func NewBillingDetails() *BillingDetails`

NewBillingDetails instantiates a new BillingDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBillingDetailsWithDefaults

`func NewBillingDetailsWithDefaults() *BillingDetails`

NewBillingDetailsWithDefaults instantiates a new BillingDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredit

`func (o *BillingDetails) GetCredit() float32`

GetCredit returns the Credit field if non-nil, zero value otherwise.

### GetCreditOk

`func (o *BillingDetails) GetCreditOk() (*float32, bool)`

GetCreditOk returns a tuple with the Credit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredit

`func (o *BillingDetails) SetCredit(v float32)`

SetCredit sets Credit field to given value.

### HasCredit

`func (o *BillingDetails) HasCredit() bool`

HasCredit returns a boolean if a field has been set.

### GetEmailCredits

`func (o *BillingDetails) GetEmailCredits() int32`

GetEmailCredits returns the EmailCredits field if non-nil, zero value otherwise.

### GetEmailCreditsOk

`func (o *BillingDetails) GetEmailCreditsOk() (*int32, bool)`

GetEmailCreditsOk returns a tuple with the EmailCredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailCredits

`func (o *BillingDetails) SetEmailCredits(v int32)`

SetEmailCredits sets EmailCredits field to given value.

### HasEmailCredits

`func (o *BillingDetails) HasEmailCredits() bool`

HasEmailCredits returns a boolean if a field has been set.

### GetPricePerEmail

`func (o *BillingDetails) GetPricePerEmail() float32`

GetPricePerEmail returns the PricePerEmail field if non-nil, zero value otherwise.

### GetPricePerEmailOk

`func (o *BillingDetails) GetPricePerEmailOk() (*float32, bool)`

GetPricePerEmailOk returns a tuple with the PricePerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerEmail

`func (o *BillingDetails) SetPricePerEmail(v float32)`

SetPricePerEmail sets PricePerEmail field to given value.

### HasPricePerEmail

`func (o *BillingDetails) HasPricePerEmail() bool`

HasPricePerEmail returns a boolean if a field has been set.

### GetAccountPaymentUrl

`func (o *BillingDetails) GetAccountPaymentUrl() string`

GetAccountPaymentUrl returns the AccountPaymentUrl field if non-nil, zero value otherwise.

### GetAccountPaymentUrlOk

`func (o *BillingDetails) GetAccountPaymentUrlOk() (*string, bool)`

GetAccountPaymentUrlOk returns a tuple with the AccountPaymentUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountPaymentUrl

`func (o *BillingDetails) SetAccountPaymentUrl(v string)`

SetAccountPaymentUrl sets AccountPaymentUrl field to given value.

### HasAccountPaymentUrl

`func (o *BillingDetails) HasAccountPaymentUrl() bool`

HasAccountPaymentUrl returns a boolean if a field has been set.

### GetAutoCreditStatus

`func (o *BillingDetails) GetAutoCreditStatus() string`

GetAutoCreditStatus returns the AutoCreditStatus field if non-nil, zero value otherwise.

### GetAutoCreditStatusOk

`func (o *BillingDetails) GetAutoCreditStatusOk() (*string, bool)`

GetAutoCreditStatusOk returns a tuple with the AutoCreditStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreditStatus

`func (o *BillingDetails) SetAutoCreditStatus(v string)`

SetAutoCreditStatus sets AutoCreditStatus field to given value.

### HasAutoCreditStatus

`func (o *BillingDetails) HasAutoCreditStatus() bool`

HasAutoCreditStatus returns a boolean if a field has been set.

### GetAutoCreditLevel

`func (o *BillingDetails) GetAutoCreditLevel() float32`

GetAutoCreditLevel returns the AutoCreditLevel field if non-nil, zero value otherwise.

### GetAutoCreditLevelOk

`func (o *BillingDetails) GetAutoCreditLevelOk() (*float32, bool)`

GetAutoCreditLevelOk returns a tuple with the AutoCreditLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreditLevel

`func (o *BillingDetails) SetAutoCreditLevel(v float32)`

SetAutoCreditLevel sets AutoCreditLevel field to given value.

### HasAutoCreditLevel

`func (o *BillingDetails) HasAutoCreditLevel() bool`

HasAutoCreditLevel returns a boolean if a field has been set.

### GetAutoCreditAmount

`func (o *BillingDetails) GetAutoCreditAmount() float32`

GetAutoCreditAmount returns the AutoCreditAmount field if non-nil, zero value otherwise.

### GetAutoCreditAmountOk

`func (o *BillingDetails) GetAutoCreditAmountOk() (*float32, bool)`

GetAutoCreditAmountOk returns a tuple with the AutoCreditAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreditAmount

`func (o *BillingDetails) SetAutoCreditAmount(v float32)`

SetAutoCreditAmount sets AutoCreditAmount field to given value.

### HasAutoCreditAmount

`func (o *BillingDetails) HasAutoCreditAmount() bool`

HasAutoCreditAmount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


