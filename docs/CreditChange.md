# CreditChange

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credits** | **int32** | The positive or negative number of credits to apply. | 
**Notes** | Pointer to **string** | An optional note recorded with the change. | [optional] 

## Methods

### NewCreditChange

`func NewCreditChange(credits int32, ) *CreditChange`

NewCreditChange instantiates a new CreditChange object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreditChangeWithDefaults

`func NewCreditChangeWithDefaults() *CreditChange`

NewCreditChangeWithDefaults instantiates a new CreditChange object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredits

`func (o *CreditChange) GetCredits() int32`

GetCredits returns the Credits field if non-nil, zero value otherwise.

### GetCreditsOk

`func (o *CreditChange) GetCreditsOk() (*int32, bool)`

GetCreditsOk returns a tuple with the Credits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredits

`func (o *CreditChange) SetCredits(v int32)`

SetCredits sets Credits field to given value.


### GetNotes

`func (o *CreditChange) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *CreditChange) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *CreditChange) SetNotes(v string)`

SetNotes sets Notes field to given value.

### HasNotes

`func (o *CreditChange) HasNotes() bool`

HasNotes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


