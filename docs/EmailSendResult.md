# EmailSendResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | **string** | Identifies the send; read what happened to it with the status operation. | 
**MessageId** | Pointer to **string** | Identifies the email itself, when the send has exactly one recipient; absent otherwise. | [optional] 

## Methods

### NewEmailSendResult

`func NewEmailSendResult(transactionId string, ) *EmailSendResult`

NewEmailSendResult instantiates a new EmailSendResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailSendResultWithDefaults

`func NewEmailSendResultWithDefaults() *EmailSendResult`

NewEmailSendResultWithDefaults instantiates a new EmailSendResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *EmailSendResult) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *EmailSendResult) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *EmailSendResult) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.


### GetMessageId

`func (o *EmailSendResult) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *EmailSendResult) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *EmailSendResult) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *EmailSendResult) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


