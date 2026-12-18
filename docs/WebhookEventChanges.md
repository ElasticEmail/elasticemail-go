# WebhookEventChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sent** | Pointer to **NullableBool** | An email was delivered. | [optional] 
**Opened** | Pointer to **NullableBool** | A recipient opened an email. | [optional] 
**Clicked** | Pointer to **NullableBool** | A recipient clicked a link in an email. | [optional] 
**Unsubscribed** | Pointer to **NullableBool** | A recipient unsubscribed. | [optional] 
**AbuseReport** | Pointer to **NullableBool** | A recipient reported an email as spam. | [optional] 
**Error** | Pointer to **NullableBool** | An email could not be delivered. | [optional] 

## Methods

### NewWebhookEventChanges

`func NewWebhookEventChanges() *WebhookEventChanges`

NewWebhookEventChanges instantiates a new WebhookEventChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookEventChangesWithDefaults

`func NewWebhookEventChangesWithDefaults() *WebhookEventChanges`

NewWebhookEventChangesWithDefaults instantiates a new WebhookEventChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSent

`func (o *WebhookEventChanges) GetSent() bool`

GetSent returns the Sent field if non-nil, zero value otherwise.

### GetSentOk

`func (o *WebhookEventChanges) GetSentOk() (*bool, bool)`

GetSentOk returns a tuple with the Sent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSent

`func (o *WebhookEventChanges) SetSent(v bool)`

SetSent sets Sent field to given value.

### HasSent

`func (o *WebhookEventChanges) HasSent() bool`

HasSent returns a boolean if a field has been set.

### SetSentNil

`func (o *WebhookEventChanges) SetSentNil(b bool)`

 SetSentNil sets the value for Sent to be an explicit nil

### UnsetSent
`func (o *WebhookEventChanges) UnsetSent()`

UnsetSent ensures that no value is present for Sent, not even an explicit nil
### GetOpened

`func (o *WebhookEventChanges) GetOpened() bool`

GetOpened returns the Opened field if non-nil, zero value otherwise.

### GetOpenedOk

`func (o *WebhookEventChanges) GetOpenedOk() (*bool, bool)`

GetOpenedOk returns a tuple with the Opened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpened

`func (o *WebhookEventChanges) SetOpened(v bool)`

SetOpened sets Opened field to given value.

### HasOpened

`func (o *WebhookEventChanges) HasOpened() bool`

HasOpened returns a boolean if a field has been set.

### SetOpenedNil

`func (o *WebhookEventChanges) SetOpenedNil(b bool)`

 SetOpenedNil sets the value for Opened to be an explicit nil

### UnsetOpened
`func (o *WebhookEventChanges) UnsetOpened()`

UnsetOpened ensures that no value is present for Opened, not even an explicit nil
### GetClicked

`func (o *WebhookEventChanges) GetClicked() bool`

GetClicked returns the Clicked field if non-nil, zero value otherwise.

### GetClickedOk

`func (o *WebhookEventChanges) GetClickedOk() (*bool, bool)`

GetClickedOk returns a tuple with the Clicked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicked

`func (o *WebhookEventChanges) SetClicked(v bool)`

SetClicked sets Clicked field to given value.

### HasClicked

`func (o *WebhookEventChanges) HasClicked() bool`

HasClicked returns a boolean if a field has been set.

### SetClickedNil

`func (o *WebhookEventChanges) SetClickedNil(b bool)`

 SetClickedNil sets the value for Clicked to be an explicit nil

### UnsetClicked
`func (o *WebhookEventChanges) UnsetClicked()`

UnsetClicked ensures that no value is present for Clicked, not even an explicit nil
### GetUnsubscribed

`func (o *WebhookEventChanges) GetUnsubscribed() bool`

GetUnsubscribed returns the Unsubscribed field if non-nil, zero value otherwise.

### GetUnsubscribedOk

`func (o *WebhookEventChanges) GetUnsubscribedOk() (*bool, bool)`

GetUnsubscribedOk returns a tuple with the Unsubscribed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribed

`func (o *WebhookEventChanges) SetUnsubscribed(v bool)`

SetUnsubscribed sets Unsubscribed field to given value.

### HasUnsubscribed

`func (o *WebhookEventChanges) HasUnsubscribed() bool`

HasUnsubscribed returns a boolean if a field has been set.

### SetUnsubscribedNil

`func (o *WebhookEventChanges) SetUnsubscribedNil(b bool)`

 SetUnsubscribedNil sets the value for Unsubscribed to be an explicit nil

### UnsetUnsubscribed
`func (o *WebhookEventChanges) UnsetUnsubscribed()`

UnsetUnsubscribed ensures that no value is present for Unsubscribed, not even an explicit nil
### GetAbuseReport

`func (o *WebhookEventChanges) GetAbuseReport() bool`

GetAbuseReport returns the AbuseReport field if non-nil, zero value otherwise.

### GetAbuseReportOk

`func (o *WebhookEventChanges) GetAbuseReportOk() (*bool, bool)`

GetAbuseReportOk returns a tuple with the AbuseReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbuseReport

`func (o *WebhookEventChanges) SetAbuseReport(v bool)`

SetAbuseReport sets AbuseReport field to given value.

### HasAbuseReport

`func (o *WebhookEventChanges) HasAbuseReport() bool`

HasAbuseReport returns a boolean if a field has been set.

### SetAbuseReportNil

`func (o *WebhookEventChanges) SetAbuseReportNil(b bool)`

 SetAbuseReportNil sets the value for AbuseReport to be an explicit nil

### UnsetAbuseReport
`func (o *WebhookEventChanges) UnsetAbuseReport()`

UnsetAbuseReport ensures that no value is present for AbuseReport, not even an explicit nil
### GetError

`func (o *WebhookEventChanges) GetError() bool`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *WebhookEventChanges) GetErrorOk() (*bool, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *WebhookEventChanges) SetError(v bool)`

SetError sets Error field to given value.

### HasError

`func (o *WebhookEventChanges) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *WebhookEventChanges) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *WebhookEventChanges) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


