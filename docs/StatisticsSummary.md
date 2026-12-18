# StatisticsSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recipients** | **int64** | Total recipients across email and SMS sends. | 
**EmailTotal** | **int64** | Total email recipients. | 
**SmsTotal** | **int64** | Total SMS recipients. | 
**Delivered** | **int64** | Recipients whose messages were delivered. | 
**Bounced** | **int64** | Recipients whose messages bounced, excluding messages not delivered or manually cancelled. | 
**InProgress** | **int64** | Recipients with messages still being processed. | 
**Opened** | **int64** | Messages opened by their recipients. | 
**Clicked** | **int64** | Messages with at least one tracked link click. | 
**Unsubscribed** | **int64** | Recipients who unsubscribed. | 
**Complaints** | **int64** | Messages reported as spam or abuse. | 
**Inbound** | **int64** | Inbound messages received by the account. | 
**ManualCancel** | **int64** | Messages manually cancelled before delivery. | 
**NotDelivered** | **int64** | Messages not delivered for reasons other than a bounce. | 

## Methods

### NewStatisticsSummary

`func NewStatisticsSummary(recipients int64, emailTotal int64, smsTotal int64, delivered int64, bounced int64, inProgress int64, opened int64, clicked int64, unsubscribed int64, complaints int64, inbound int64, manualCancel int64, notDelivered int64, ) *StatisticsSummary`

NewStatisticsSummary instantiates a new StatisticsSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatisticsSummaryWithDefaults

`func NewStatisticsSummaryWithDefaults() *StatisticsSummary`

NewStatisticsSummaryWithDefaults instantiates a new StatisticsSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecipients

`func (o *StatisticsSummary) GetRecipients() int64`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *StatisticsSummary) GetRecipientsOk() (*int64, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *StatisticsSummary) SetRecipients(v int64)`

SetRecipients sets Recipients field to given value.


### GetEmailTotal

`func (o *StatisticsSummary) GetEmailTotal() int64`

GetEmailTotal returns the EmailTotal field if non-nil, zero value otherwise.

### GetEmailTotalOk

`func (o *StatisticsSummary) GetEmailTotalOk() (*int64, bool)`

GetEmailTotalOk returns a tuple with the EmailTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailTotal

`func (o *StatisticsSummary) SetEmailTotal(v int64)`

SetEmailTotal sets EmailTotal field to given value.


### GetSmsTotal

`func (o *StatisticsSummary) GetSmsTotal() int64`

GetSmsTotal returns the SmsTotal field if non-nil, zero value otherwise.

### GetSmsTotalOk

`func (o *StatisticsSummary) GetSmsTotalOk() (*int64, bool)`

GetSmsTotalOk returns a tuple with the SmsTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsTotal

`func (o *StatisticsSummary) SetSmsTotal(v int64)`

SetSmsTotal sets SmsTotal field to given value.


### GetDelivered

`func (o *StatisticsSummary) GetDelivered() int64`

GetDelivered returns the Delivered field if non-nil, zero value otherwise.

### GetDeliveredOk

`func (o *StatisticsSummary) GetDeliveredOk() (*int64, bool)`

GetDeliveredOk returns a tuple with the Delivered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelivered

`func (o *StatisticsSummary) SetDelivered(v int64)`

SetDelivered sets Delivered field to given value.


### GetBounced

`func (o *StatisticsSummary) GetBounced() int64`

GetBounced returns the Bounced field if non-nil, zero value otherwise.

### GetBouncedOk

`func (o *StatisticsSummary) GetBouncedOk() (*int64, bool)`

GetBouncedOk returns a tuple with the Bounced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBounced

`func (o *StatisticsSummary) SetBounced(v int64)`

SetBounced sets Bounced field to given value.


### GetInProgress

`func (o *StatisticsSummary) GetInProgress() int64`

GetInProgress returns the InProgress field if non-nil, zero value otherwise.

### GetInProgressOk

`func (o *StatisticsSummary) GetInProgressOk() (*int64, bool)`

GetInProgressOk returns a tuple with the InProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInProgress

`func (o *StatisticsSummary) SetInProgress(v int64)`

SetInProgress sets InProgress field to given value.


### GetOpened

`func (o *StatisticsSummary) GetOpened() int64`

GetOpened returns the Opened field if non-nil, zero value otherwise.

### GetOpenedOk

`func (o *StatisticsSummary) GetOpenedOk() (*int64, bool)`

GetOpenedOk returns a tuple with the Opened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpened

`func (o *StatisticsSummary) SetOpened(v int64)`

SetOpened sets Opened field to given value.


### GetClicked

`func (o *StatisticsSummary) GetClicked() int64`

GetClicked returns the Clicked field if non-nil, zero value otherwise.

### GetClickedOk

`func (o *StatisticsSummary) GetClickedOk() (*int64, bool)`

GetClickedOk returns a tuple with the Clicked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicked

`func (o *StatisticsSummary) SetClicked(v int64)`

SetClicked sets Clicked field to given value.


### GetUnsubscribed

`func (o *StatisticsSummary) GetUnsubscribed() int64`

GetUnsubscribed returns the Unsubscribed field if non-nil, zero value otherwise.

### GetUnsubscribedOk

`func (o *StatisticsSummary) GetUnsubscribedOk() (*int64, bool)`

GetUnsubscribedOk returns a tuple with the Unsubscribed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribed

`func (o *StatisticsSummary) SetUnsubscribed(v int64)`

SetUnsubscribed sets Unsubscribed field to given value.


### GetComplaints

`func (o *StatisticsSummary) GetComplaints() int64`

GetComplaints returns the Complaints field if non-nil, zero value otherwise.

### GetComplaintsOk

`func (o *StatisticsSummary) GetComplaintsOk() (*int64, bool)`

GetComplaintsOk returns a tuple with the Complaints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplaints

`func (o *StatisticsSummary) SetComplaints(v int64)`

SetComplaints sets Complaints field to given value.


### GetInbound

`func (o *StatisticsSummary) GetInbound() int64`

GetInbound returns the Inbound field if non-nil, zero value otherwise.

### GetInboundOk

`func (o *StatisticsSummary) GetInboundOk() (*int64, bool)`

GetInboundOk returns a tuple with the Inbound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInbound

`func (o *StatisticsSummary) SetInbound(v int64)`

SetInbound sets Inbound field to given value.


### GetManualCancel

`func (o *StatisticsSummary) GetManualCancel() int64`

GetManualCancel returns the ManualCancel field if non-nil, zero value otherwise.

### GetManualCancelOk

`func (o *StatisticsSummary) GetManualCancelOk() (*int64, bool)`

GetManualCancelOk returns a tuple with the ManualCancel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManualCancel

`func (o *StatisticsSummary) SetManualCancel(v int64)`

SetManualCancel sets ManualCancel field to given value.


### GetNotDelivered

`func (o *StatisticsSummary) GetNotDelivered() int64`

GetNotDelivered returns the NotDelivered field if non-nil, zero value otherwise.

### GetNotDeliveredOk

`func (o *StatisticsSummary) GetNotDeliveredOk() (*int64, bool)`

GetNotDeliveredOk returns a tuple with the NotDelivered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotDelivered

`func (o *StatisticsSummary) SetNotDelivered(v int64)`

SetNotDelivered sets NotDelivered field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


