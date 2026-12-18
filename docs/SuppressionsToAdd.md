# SuppressionsToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emails** | **[]string** | Email addresses to suppress. A request may contain at most 1,000. | 
**Type** | [**SuppressionType**](SuppressionType.md) |  | 

## Methods

### NewSuppressionsToAdd

`func NewSuppressionsToAdd(emails []string, type_ SuppressionType, ) *SuppressionsToAdd`

NewSuppressionsToAdd instantiates a new SuppressionsToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSuppressionsToAddWithDefaults

`func NewSuppressionsToAddWithDefaults() *SuppressionsToAdd`

NewSuppressionsToAddWithDefaults instantiates a new SuppressionsToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmails

`func (o *SuppressionsToAdd) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *SuppressionsToAdd) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *SuppressionsToAdd) SetEmails(v []string)`

SetEmails sets Emails field to given value.


### GetType

`func (o *SuppressionsToAdd) GetType() SuppressionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SuppressionsToAdd) GetTypeOk() (*SuppressionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SuppressionsToAdd) SetType(v SuppressionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


