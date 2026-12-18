# BulkEmail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recipients** | [**[]BulkEmailRecipient**](BulkEmailRecipient.md) | The recipients. Each gets an email of their own and does not see the others. | 
**Content** | [**EmailContent**](EmailContent.md) |  | 
**Options** | Pointer to [**EmailOptions**](EmailOptions.md) |  | [optional] 

## Methods

### NewBulkEmail

`func NewBulkEmail(recipients []BulkEmailRecipient, content EmailContent, ) *BulkEmail`

NewBulkEmail instantiates a new BulkEmail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkEmailWithDefaults

`func NewBulkEmailWithDefaults() *BulkEmail`

NewBulkEmailWithDefaults instantiates a new BulkEmail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecipients

`func (o *BulkEmail) GetRecipients() []BulkEmailRecipient`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *BulkEmail) GetRecipientsOk() (*[]BulkEmailRecipient, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *BulkEmail) SetRecipients(v []BulkEmailRecipient)`

SetRecipients sets Recipients field to given value.


### GetContent

`func (o *BulkEmail) GetContent() EmailContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *BulkEmail) GetContentOk() (*EmailContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *BulkEmail) SetContent(v EmailContent)`

SetContent sets Content field to given value.


### GetOptions

`func (o *BulkEmail) GetOptions() EmailOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *BulkEmail) GetOptionsOk() (*EmailOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *BulkEmail) SetOptions(v EmailOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *BulkEmail) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


