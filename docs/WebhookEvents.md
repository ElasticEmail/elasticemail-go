# WebhookEvents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sent** | **bool** | An email was delivered. | 
**Opened** | **bool** | A recipient opened an email. | 
**Clicked** | **bool** | A recipient clicked a link in an email. | 
**Unsubscribed** | **bool** | A recipient unsubscribed. | 
**AbuseReport** | **bool** | A recipient reported an email as spam. | 
**Error** | **bool** | An email could not be delivered. | 

## Methods

### NewWebhookEvents

`func NewWebhookEvents(sent bool, opened bool, clicked bool, unsubscribed bool, abuseReport bool, error_ bool, ) *WebhookEvents`

NewWebhookEvents instantiates a new WebhookEvents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookEventsWithDefaults

`func NewWebhookEventsWithDefaults() *WebhookEvents`

NewWebhookEventsWithDefaults instantiates a new WebhookEvents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSent

`func (o *WebhookEvents) GetSent() bool`

GetSent returns the Sent field if non-nil, zero value otherwise.

### GetSentOk

`func (o *WebhookEvents) GetSentOk() (*bool, bool)`

GetSentOk returns a tuple with the Sent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSent

`func (o *WebhookEvents) SetSent(v bool)`

SetSent sets Sent field to given value.


### GetOpened

`func (o *WebhookEvents) GetOpened() bool`

GetOpened returns the Opened field if non-nil, zero value otherwise.

### GetOpenedOk

`func (o *WebhookEvents) GetOpenedOk() (*bool, bool)`

GetOpenedOk returns a tuple with the Opened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpened

`func (o *WebhookEvents) SetOpened(v bool)`

SetOpened sets Opened field to given value.


### GetClicked

`func (o *WebhookEvents) GetClicked() bool`

GetClicked returns the Clicked field if non-nil, zero value otherwise.

### GetClickedOk

`func (o *WebhookEvents) GetClickedOk() (*bool, bool)`

GetClickedOk returns a tuple with the Clicked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicked

`func (o *WebhookEvents) SetClicked(v bool)`

SetClicked sets Clicked field to given value.


### GetUnsubscribed

`func (o *WebhookEvents) GetUnsubscribed() bool`

GetUnsubscribed returns the Unsubscribed field if non-nil, zero value otherwise.

### GetUnsubscribedOk

`func (o *WebhookEvents) GetUnsubscribedOk() (*bool, bool)`

GetUnsubscribedOk returns a tuple with the Unsubscribed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribed

`func (o *WebhookEvents) SetUnsubscribed(v bool)`

SetUnsubscribed sets Unsubscribed field to given value.


### GetAbuseReport

`func (o *WebhookEvents) GetAbuseReport() bool`

GetAbuseReport returns the AbuseReport field if non-nil, zero value otherwise.

### GetAbuseReportOk

`func (o *WebhookEvents) GetAbuseReportOk() (*bool, bool)`

GetAbuseReportOk returns a tuple with the AbuseReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbuseReport

`func (o *WebhookEvents) SetAbuseReport(v bool)`

SetAbuseReport sets AbuseReport field to given value.


### GetError

`func (o *WebhookEvents) GetError() bool`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *WebhookEvents) GetErrorOk() (*bool, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *WebhookEvents) SetError(v bool)`

SetError sets Error field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


