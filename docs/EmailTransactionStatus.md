# EmailTransactionStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | **string** | The send&#39;s transaction id. | 
**Progress** | [**EmailTransactionProgress**](EmailTransactionProgress.md) |  | 
**RecipientCount** | **int32** | How many recipients the send has. | 
**PendingCount** | **int32** | How many emails are still waiting to be sent or retried. | 
**DeliveredCount** | **int32** | How many emails were delivered. | 
**FailedCount** | **int32** | How many emails were not delivered; Failed says which and why. | 
**OpenedCount** | **int32** | How many delivered emails were opened. | 
**ClickedCount** | **int32** | How many delivered emails had a link clicked. | 
**UnsubscribedCount** | **int32** | How many recipients unsubscribed. | 
**AbuseReportCount** | **int32** | How many recipients reported the email as spam. | 
**Failed** | [**[]EmailRecipientFailure**](EmailRecipientFailure.md) | Every recipient that was not delivered, and why. Empty when there is none. | 
**Recipients** | Pointer to [**EmailTransactionRecipients**](EmailTransactionRecipients.md) |  | [optional] 
**MessageIds** | Pointer to **[]string** | The message id of every email in the send, when includeMessageIds was asked for. | [optional] 

## Methods

### NewEmailTransactionStatus

`func NewEmailTransactionStatus(transactionId string, progress EmailTransactionProgress, recipientCount int32, pendingCount int32, deliveredCount int32, failedCount int32, openedCount int32, clickedCount int32, unsubscribedCount int32, abuseReportCount int32, failed []EmailRecipientFailure, ) *EmailTransactionStatus`

NewEmailTransactionStatus instantiates a new EmailTransactionStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailTransactionStatusWithDefaults

`func NewEmailTransactionStatusWithDefaults() *EmailTransactionStatus`

NewEmailTransactionStatusWithDefaults instantiates a new EmailTransactionStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *EmailTransactionStatus) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *EmailTransactionStatus) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *EmailTransactionStatus) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.


### GetProgress

`func (o *EmailTransactionStatus) GetProgress() EmailTransactionProgress`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *EmailTransactionStatus) GetProgressOk() (*EmailTransactionProgress, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *EmailTransactionStatus) SetProgress(v EmailTransactionProgress)`

SetProgress sets Progress field to given value.


### GetRecipientCount

`func (o *EmailTransactionStatus) GetRecipientCount() int32`

GetRecipientCount returns the RecipientCount field if non-nil, zero value otherwise.

### GetRecipientCountOk

`func (o *EmailTransactionStatus) GetRecipientCountOk() (*int32, bool)`

GetRecipientCountOk returns a tuple with the RecipientCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipientCount

`func (o *EmailTransactionStatus) SetRecipientCount(v int32)`

SetRecipientCount sets RecipientCount field to given value.


### GetPendingCount

`func (o *EmailTransactionStatus) GetPendingCount() int32`

GetPendingCount returns the PendingCount field if non-nil, zero value otherwise.

### GetPendingCountOk

`func (o *EmailTransactionStatus) GetPendingCountOk() (*int32, bool)`

GetPendingCountOk returns a tuple with the PendingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingCount

`func (o *EmailTransactionStatus) SetPendingCount(v int32)`

SetPendingCount sets PendingCount field to given value.


### GetDeliveredCount

`func (o *EmailTransactionStatus) GetDeliveredCount() int32`

GetDeliveredCount returns the DeliveredCount field if non-nil, zero value otherwise.

### GetDeliveredCountOk

`func (o *EmailTransactionStatus) GetDeliveredCountOk() (*int32, bool)`

GetDeliveredCountOk returns a tuple with the DeliveredCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveredCount

`func (o *EmailTransactionStatus) SetDeliveredCount(v int32)`

SetDeliveredCount sets DeliveredCount field to given value.


### GetFailedCount

`func (o *EmailTransactionStatus) GetFailedCount() int32`

GetFailedCount returns the FailedCount field if non-nil, zero value otherwise.

### GetFailedCountOk

`func (o *EmailTransactionStatus) GetFailedCountOk() (*int32, bool)`

GetFailedCountOk returns a tuple with the FailedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedCount

`func (o *EmailTransactionStatus) SetFailedCount(v int32)`

SetFailedCount sets FailedCount field to given value.


### GetOpenedCount

`func (o *EmailTransactionStatus) GetOpenedCount() int32`

GetOpenedCount returns the OpenedCount field if non-nil, zero value otherwise.

### GetOpenedCountOk

`func (o *EmailTransactionStatus) GetOpenedCountOk() (*int32, bool)`

GetOpenedCountOk returns a tuple with the OpenedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpenedCount

`func (o *EmailTransactionStatus) SetOpenedCount(v int32)`

SetOpenedCount sets OpenedCount field to given value.


### GetClickedCount

`func (o *EmailTransactionStatus) GetClickedCount() int32`

GetClickedCount returns the ClickedCount field if non-nil, zero value otherwise.

### GetClickedCountOk

`func (o *EmailTransactionStatus) GetClickedCountOk() (*int32, bool)`

GetClickedCountOk returns a tuple with the ClickedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClickedCount

`func (o *EmailTransactionStatus) SetClickedCount(v int32)`

SetClickedCount sets ClickedCount field to given value.


### GetUnsubscribedCount

`func (o *EmailTransactionStatus) GetUnsubscribedCount() int32`

GetUnsubscribedCount returns the UnsubscribedCount field if non-nil, zero value otherwise.

### GetUnsubscribedCountOk

`func (o *EmailTransactionStatus) GetUnsubscribedCountOk() (*int32, bool)`

GetUnsubscribedCountOk returns a tuple with the UnsubscribedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribedCount

`func (o *EmailTransactionStatus) SetUnsubscribedCount(v int32)`

SetUnsubscribedCount sets UnsubscribedCount field to given value.


### GetAbuseReportCount

`func (o *EmailTransactionStatus) GetAbuseReportCount() int32`

GetAbuseReportCount returns the AbuseReportCount field if non-nil, zero value otherwise.

### GetAbuseReportCountOk

`func (o *EmailTransactionStatus) GetAbuseReportCountOk() (*int32, bool)`

GetAbuseReportCountOk returns a tuple with the AbuseReportCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbuseReportCount

`func (o *EmailTransactionStatus) SetAbuseReportCount(v int32)`

SetAbuseReportCount sets AbuseReportCount field to given value.


### GetFailed

`func (o *EmailTransactionStatus) GetFailed() []EmailRecipientFailure`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *EmailTransactionStatus) GetFailedOk() (*[]EmailRecipientFailure, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *EmailTransactionStatus) SetFailed(v []EmailRecipientFailure)`

SetFailed sets Failed field to given value.


### GetRecipients

`func (o *EmailTransactionStatus) GetRecipients() EmailTransactionRecipients`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *EmailTransactionStatus) GetRecipientsOk() (*EmailTransactionRecipients, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *EmailTransactionStatus) SetRecipients(v EmailTransactionRecipients)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *EmailTransactionStatus) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.

### GetMessageIds

`func (o *EmailTransactionStatus) GetMessageIds() []string`

GetMessageIds returns the MessageIds field if non-nil, zero value otherwise.

### GetMessageIdsOk

`func (o *EmailTransactionStatus) GetMessageIdsOk() (*[]string, bool)`

GetMessageIdsOk returns a tuple with the MessageIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageIds

`func (o *EmailTransactionStatus) SetMessageIds(v []string)`

SetMessageIds sets MessageIds field to given value.

### HasMessageIds

`func (o *EmailTransactionStatus) HasMessageIds() bool`

HasMessageIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


