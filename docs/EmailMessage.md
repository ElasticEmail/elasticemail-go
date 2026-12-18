# EmailMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MessageId** | **string** | The email&#39;s message id. | 
**TransactionId** | **string** | The send it belongs to. | 
**From** | Pointer to **string** | The sender. | [optional] 
**EnvelopeFrom** | Pointer to **string** | The envelope (return-path) sender. | [optional] 
**To** | **string** | The recipient. | 
**Subject** | Pointer to **string** | The subject line. | [optional] 
**Body** | Pointer to **string** | The body as HTML. | [optional] 
**Status** | [**EmailMessageStatus**](EmailMessageStatus.md) |  | 
**StatusChangedAt** | **time.Time** | When the status last changed. | 
**SentAt** | Pointer to **NullableTime** | When the email was sent, once it has been. | [optional] 
**OpenedAt** | Pointer to **NullableTime** | When the email was first opened, if it has been. | [optional] 
**ClickedAt** | Pointer to **NullableTime** | When a link in the email was first clicked, if one has been. | [optional] 
**Error** | Pointer to **string** | Why the email was not delivered, when it was not. | [optional] 
**Attachments** | [**[]EmailMessageAttachment**](EmailMessageAttachment.md) | The files the email carried. | 

## Methods

### NewEmailMessage

`func NewEmailMessage(messageId string, transactionId string, to string, status EmailMessageStatus, statusChangedAt time.Time, attachments []EmailMessageAttachment, ) *EmailMessage`

NewEmailMessage instantiates a new EmailMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailMessageWithDefaults

`func NewEmailMessageWithDefaults() *EmailMessage`

NewEmailMessageWithDefaults instantiates a new EmailMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessageId

`func (o *EmailMessage) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *EmailMessage) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *EmailMessage) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.


### GetTransactionId

`func (o *EmailMessage) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *EmailMessage) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *EmailMessage) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.


### GetFrom

`func (o *EmailMessage) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *EmailMessage) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *EmailMessage) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *EmailMessage) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetEnvelopeFrom

`func (o *EmailMessage) GetEnvelopeFrom() string`

GetEnvelopeFrom returns the EnvelopeFrom field if non-nil, zero value otherwise.

### GetEnvelopeFromOk

`func (o *EmailMessage) GetEnvelopeFromOk() (*string, bool)`

GetEnvelopeFromOk returns a tuple with the EnvelopeFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvelopeFrom

`func (o *EmailMessage) SetEnvelopeFrom(v string)`

SetEnvelopeFrom sets EnvelopeFrom field to given value.

### HasEnvelopeFrom

`func (o *EmailMessage) HasEnvelopeFrom() bool`

HasEnvelopeFrom returns a boolean if a field has been set.

### GetTo

`func (o *EmailMessage) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *EmailMessage) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *EmailMessage) SetTo(v string)`

SetTo sets To field to given value.


### GetSubject

`func (o *EmailMessage) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *EmailMessage) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *EmailMessage) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *EmailMessage) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetBody

`func (o *EmailMessage) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *EmailMessage) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *EmailMessage) SetBody(v string)`

SetBody sets Body field to given value.

### HasBody

`func (o *EmailMessage) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetStatus

`func (o *EmailMessage) GetStatus() EmailMessageStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EmailMessage) GetStatusOk() (*EmailMessageStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EmailMessage) SetStatus(v EmailMessageStatus)`

SetStatus sets Status field to given value.


### GetStatusChangedAt

`func (o *EmailMessage) GetStatusChangedAt() time.Time`

GetStatusChangedAt returns the StatusChangedAt field if non-nil, zero value otherwise.

### GetStatusChangedAtOk

`func (o *EmailMessage) GetStatusChangedAtOk() (*time.Time, bool)`

GetStatusChangedAtOk returns a tuple with the StatusChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusChangedAt

`func (o *EmailMessage) SetStatusChangedAt(v time.Time)`

SetStatusChangedAt sets StatusChangedAt field to given value.


### GetSentAt

`func (o *EmailMessage) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *EmailMessage) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *EmailMessage) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *EmailMessage) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.

### SetSentAtNil

`func (o *EmailMessage) SetSentAtNil(b bool)`

 SetSentAtNil sets the value for SentAt to be an explicit nil

### UnsetSentAt
`func (o *EmailMessage) UnsetSentAt()`

UnsetSentAt ensures that no value is present for SentAt, not even an explicit nil
### GetOpenedAt

`func (o *EmailMessage) GetOpenedAt() time.Time`

GetOpenedAt returns the OpenedAt field if non-nil, zero value otherwise.

### GetOpenedAtOk

`func (o *EmailMessage) GetOpenedAtOk() (*time.Time, bool)`

GetOpenedAtOk returns a tuple with the OpenedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpenedAt

`func (o *EmailMessage) SetOpenedAt(v time.Time)`

SetOpenedAt sets OpenedAt field to given value.

### HasOpenedAt

`func (o *EmailMessage) HasOpenedAt() bool`

HasOpenedAt returns a boolean if a field has been set.

### SetOpenedAtNil

`func (o *EmailMessage) SetOpenedAtNil(b bool)`

 SetOpenedAtNil sets the value for OpenedAt to be an explicit nil

### UnsetOpenedAt
`func (o *EmailMessage) UnsetOpenedAt()`

UnsetOpenedAt ensures that no value is present for OpenedAt, not even an explicit nil
### GetClickedAt

`func (o *EmailMessage) GetClickedAt() time.Time`

GetClickedAt returns the ClickedAt field if non-nil, zero value otherwise.

### GetClickedAtOk

`func (o *EmailMessage) GetClickedAtOk() (*time.Time, bool)`

GetClickedAtOk returns a tuple with the ClickedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClickedAt

`func (o *EmailMessage) SetClickedAt(v time.Time)`

SetClickedAt sets ClickedAt field to given value.

### HasClickedAt

`func (o *EmailMessage) HasClickedAt() bool`

HasClickedAt returns a boolean if a field has been set.

### SetClickedAtNil

`func (o *EmailMessage) SetClickedAtNil(b bool)`

 SetClickedAtNil sets the value for ClickedAt to be an explicit nil

### UnsetClickedAt
`func (o *EmailMessage) UnsetClickedAt()`

UnsetClickedAt ensures that no value is present for ClickedAt, not even an explicit nil
### GetError

`func (o *EmailMessage) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *EmailMessage) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *EmailMessage) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *EmailMessage) HasError() bool`

HasError returns a boolean if a field has been set.

### GetAttachments

`func (o *EmailMessage) GetAttachments() []EmailMessageAttachment`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *EmailMessage) GetAttachmentsOk() (*[]EmailMessageAttachment, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *EmailMessage) SetAttachments(v []EmailMessageAttachment)`

SetAttachments sets Attachments field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


