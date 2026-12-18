# ChannelStatisticsSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChannelName** | **string** | Name of the channel or campaign these totals describe. | 
**Recipients** | **int64** | Total email recipients. | 
**EmailTotal** | **int64** | Total email recipients. | 
**Delivered** | **int64** | Recipients whose messages were delivered. | 
**Bounced** | **int64** | Recipients whose messages bounced. | 
**Opened** | **int64** | Messages opened by their recipients. | 
**Clicked** | **int64** | Messages with at least one tracked link click. | 
**Unsubscribed** | **int64** | Recipients who unsubscribed. | 
**Complaints** | **int64** | Messages reported as spam or abuse. | 

## Methods

### NewChannelStatisticsSummary

`func NewChannelStatisticsSummary(channelName string, recipients int64, emailTotal int64, delivered int64, bounced int64, opened int64, clicked int64, unsubscribed int64, complaints int64, ) *ChannelStatisticsSummary`

NewChannelStatisticsSummary instantiates a new ChannelStatisticsSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelStatisticsSummaryWithDefaults

`func NewChannelStatisticsSummaryWithDefaults() *ChannelStatisticsSummary`

NewChannelStatisticsSummaryWithDefaults instantiates a new ChannelStatisticsSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannelName

`func (o *ChannelStatisticsSummary) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *ChannelStatisticsSummary) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *ChannelStatisticsSummary) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.


### GetRecipients

`func (o *ChannelStatisticsSummary) GetRecipients() int64`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *ChannelStatisticsSummary) GetRecipientsOk() (*int64, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *ChannelStatisticsSummary) SetRecipients(v int64)`

SetRecipients sets Recipients field to given value.


### GetEmailTotal

`func (o *ChannelStatisticsSummary) GetEmailTotal() int64`

GetEmailTotal returns the EmailTotal field if non-nil, zero value otherwise.

### GetEmailTotalOk

`func (o *ChannelStatisticsSummary) GetEmailTotalOk() (*int64, bool)`

GetEmailTotalOk returns a tuple with the EmailTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailTotal

`func (o *ChannelStatisticsSummary) SetEmailTotal(v int64)`

SetEmailTotal sets EmailTotal field to given value.


### GetDelivered

`func (o *ChannelStatisticsSummary) GetDelivered() int64`

GetDelivered returns the Delivered field if non-nil, zero value otherwise.

### GetDeliveredOk

`func (o *ChannelStatisticsSummary) GetDeliveredOk() (*int64, bool)`

GetDeliveredOk returns a tuple with the Delivered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelivered

`func (o *ChannelStatisticsSummary) SetDelivered(v int64)`

SetDelivered sets Delivered field to given value.


### GetBounced

`func (o *ChannelStatisticsSummary) GetBounced() int64`

GetBounced returns the Bounced field if non-nil, zero value otherwise.

### GetBouncedOk

`func (o *ChannelStatisticsSummary) GetBouncedOk() (*int64, bool)`

GetBouncedOk returns a tuple with the Bounced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBounced

`func (o *ChannelStatisticsSummary) SetBounced(v int64)`

SetBounced sets Bounced field to given value.


### GetOpened

`func (o *ChannelStatisticsSummary) GetOpened() int64`

GetOpened returns the Opened field if non-nil, zero value otherwise.

### GetOpenedOk

`func (o *ChannelStatisticsSummary) GetOpenedOk() (*int64, bool)`

GetOpenedOk returns a tuple with the Opened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpened

`func (o *ChannelStatisticsSummary) SetOpened(v int64)`

SetOpened sets Opened field to given value.


### GetClicked

`func (o *ChannelStatisticsSummary) GetClicked() int64`

GetClicked returns the Clicked field if non-nil, zero value otherwise.

### GetClickedOk

`func (o *ChannelStatisticsSummary) GetClickedOk() (*int64, bool)`

GetClickedOk returns a tuple with the Clicked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicked

`func (o *ChannelStatisticsSummary) SetClicked(v int64)`

SetClicked sets Clicked field to given value.


### GetUnsubscribed

`func (o *ChannelStatisticsSummary) GetUnsubscribed() int64`

GetUnsubscribed returns the Unsubscribed field if non-nil, zero value otherwise.

### GetUnsubscribedOk

`func (o *ChannelStatisticsSummary) GetUnsubscribedOk() (*int64, bool)`

GetUnsubscribedOk returns a tuple with the Unsubscribed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribed

`func (o *ChannelStatisticsSummary) SetUnsubscribed(v int64)`

SetUnsubscribed sets Unsubscribed field to given value.


### GetComplaints

`func (o *ChannelStatisticsSummary) GetComplaints() int64`

GetComplaints returns the Complaints field if non-nil, zero value otherwise.

### GetComplaintsOk

`func (o *ChannelStatisticsSummary) GetComplaintsOk() (*int64, bool)`

GetComplaintsOk returns a tuple with the Complaints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplaints

`func (o *ChannelStatisticsSummary) SetComplaints(v int64)`

SetComplaints sets Complaints field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


