# TransactionalEmailRecipients

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**To** | **[]string** | Addresses the email is sent to, e.g. anna@example.org. At least one is required. | 
**CC** | Pointer to **[]string** | Addresses copied in, visible to every recipient. | [optional] 
**BCC** | Pointer to **[]string** | Addresses copied in without the other recipients seeing them. | [optional] 

## Methods

### NewTransactionalEmailRecipients

`func NewTransactionalEmailRecipients(to []string, ) *TransactionalEmailRecipients`

NewTransactionalEmailRecipients instantiates a new TransactionalEmailRecipients object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransactionalEmailRecipientsWithDefaults

`func NewTransactionalEmailRecipientsWithDefaults() *TransactionalEmailRecipients`

NewTransactionalEmailRecipientsWithDefaults instantiates a new TransactionalEmailRecipients object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTo

`func (o *TransactionalEmailRecipients) GetTo() []string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *TransactionalEmailRecipients) GetToOk() (*[]string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *TransactionalEmailRecipients) SetTo(v []string)`

SetTo sets To field to given value.


### GetCC

`func (o *TransactionalEmailRecipients) GetCC() []string`

GetCC returns the CC field if non-nil, zero value otherwise.

### GetCCOk

`func (o *TransactionalEmailRecipients) GetCCOk() (*[]string, bool)`

GetCCOk returns a tuple with the CC field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCC

`func (o *TransactionalEmailRecipients) SetCC(v []string)`

SetCC sets CC field to given value.

### HasCC

`func (o *TransactionalEmailRecipients) HasCC() bool`

HasCC returns a boolean if a field has been set.

### GetBCC

`func (o *TransactionalEmailRecipients) GetBCC() []string`

GetBCC returns the BCC field if non-nil, zero value otherwise.

### GetBCCOk

`func (o *TransactionalEmailRecipients) GetBCCOk() (*[]string, bool)`

GetBCCOk returns a tuple with the BCC field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBCC

`func (o *TransactionalEmailRecipients) SetBCC(v []string)`

SetBCC sets BCC field to given value.

### HasBCC

`func (o *TransactionalEmailRecipients) HasBCC() bool`

HasBCC returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


