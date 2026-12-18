# TransactionalEmail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recipients** | [**TransactionalEmailRecipients**](TransactionalEmailRecipients.md) |  | 
**Content** | [**EmailContent**](EmailContent.md) |  | 
**Options** | Pointer to [**EmailOptions**](EmailOptions.md) |  | [optional] 

## Methods

### NewTransactionalEmail

`func NewTransactionalEmail(recipients TransactionalEmailRecipients, content EmailContent, ) *TransactionalEmail`

NewTransactionalEmail instantiates a new TransactionalEmail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransactionalEmailWithDefaults

`func NewTransactionalEmailWithDefaults() *TransactionalEmail`

NewTransactionalEmailWithDefaults instantiates a new TransactionalEmail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecipients

`func (o *TransactionalEmail) GetRecipients() TransactionalEmailRecipients`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *TransactionalEmail) GetRecipientsOk() (*TransactionalEmailRecipients, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *TransactionalEmail) SetRecipients(v TransactionalEmailRecipients)`

SetRecipients sets Recipients field to given value.


### GetContent

`func (o *TransactionalEmail) GetContent() EmailContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *TransactionalEmail) GetContentOk() (*EmailContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *TransactionalEmail) SetContent(v EmailContent)`

SetContent sets Content field to given value.


### GetOptions

`func (o *TransactionalEmail) GetOptions() EmailOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *TransactionalEmail) GetOptionsOk() (*EmailOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *TransactionalEmail) SetOptions(v EmailOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *TransactionalEmail) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


