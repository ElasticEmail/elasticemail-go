# BulkEmailRecipient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The recipient&#39;s address, e.g. anna@example.org. | 
**Fields** | Pointer to [**[]EmailMergeField**](EmailMergeField.md) | Merge fields for this recipient&#39;s copy, used in the content as {name}. A field named here wins over the content&#39;s shared Merge field of the same name. | [optional] 

## Methods

### NewBulkEmailRecipient

`func NewBulkEmailRecipient(email string, ) *BulkEmailRecipient`

NewBulkEmailRecipient instantiates a new BulkEmailRecipient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkEmailRecipientWithDefaults

`func NewBulkEmailRecipientWithDefaults() *BulkEmailRecipient`

NewBulkEmailRecipientWithDefaults instantiates a new BulkEmailRecipient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *BulkEmailRecipient) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *BulkEmailRecipient) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *BulkEmailRecipient) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetFields

`func (o *BulkEmailRecipient) GetFields() []EmailMergeField`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *BulkEmailRecipient) GetFieldsOk() (*[]EmailMergeField, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *BulkEmailRecipient) SetFields(v []EmailMergeField)`

SetFields sets Fields field to given value.

### HasFields

`func (o *BulkEmailRecipient) HasFields() bool`

HasFields returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


