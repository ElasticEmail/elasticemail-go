# WebhookChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New name, at most 150 characters. Left out or null keeps the current one; a blank name is refused. | [optional] 
**Url** | Pointer to **string** | New absolute http or https URL, at most 200 characters, that leads to a public internet address, not a private, loopback or other internal one. A URL other than the current one must answer a test notification, sent and signed the way the webhook sends, with a 2xx status before it is saved; the current URL sent back unchanged is not tested again. Left out or null keeps the current one; an empty URL is refused. | [optional] 
**IsEnabled** | Pointer to **NullableBool** | True to send notifications, false to stop sending them. Left out or null keeps the current state. | [optional] 
**Events** | Pointer to [**WebhookEventChanges**](WebhookEventChanges.md) |  | [optional] 
**NotifyOncePerEmail** | Pointer to **NullableBool** | True to send only the first occurrence of each event for an email, false to send every occurrence. Left out or null keeps the current setting. | [optional] 

## Methods

### NewWebhookChanges

`func NewWebhookChanges() *WebhookChanges`

NewWebhookChanges instantiates a new WebhookChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookChangesWithDefaults

`func NewWebhookChangesWithDefaults() *WebhookChanges`

NewWebhookChangesWithDefaults instantiates a new WebhookChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *WebhookChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WebhookChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WebhookChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WebhookChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUrl

`func (o *WebhookChanges) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *WebhookChanges) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *WebhookChanges) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *WebhookChanges) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetIsEnabled

`func (o *WebhookChanges) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *WebhookChanges) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *WebhookChanges) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *WebhookChanges) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### SetIsEnabledNil

`func (o *WebhookChanges) SetIsEnabledNil(b bool)`

 SetIsEnabledNil sets the value for IsEnabled to be an explicit nil

### UnsetIsEnabled
`func (o *WebhookChanges) UnsetIsEnabled()`

UnsetIsEnabled ensures that no value is present for IsEnabled, not even an explicit nil
### GetEvents

`func (o *WebhookChanges) GetEvents() WebhookEventChanges`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *WebhookChanges) GetEventsOk() (*WebhookEventChanges, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *WebhookChanges) SetEvents(v WebhookEventChanges)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *WebhookChanges) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetNotifyOncePerEmail

`func (o *WebhookChanges) GetNotifyOncePerEmail() bool`

GetNotifyOncePerEmail returns the NotifyOncePerEmail field if non-nil, zero value otherwise.

### GetNotifyOncePerEmailOk

`func (o *WebhookChanges) GetNotifyOncePerEmailOk() (*bool, bool)`

GetNotifyOncePerEmailOk returns a tuple with the NotifyOncePerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOncePerEmail

`func (o *WebhookChanges) SetNotifyOncePerEmail(v bool)`

SetNotifyOncePerEmail sets NotifyOncePerEmail field to given value.

### HasNotifyOncePerEmail

`func (o *WebhookChanges) HasNotifyOncePerEmail() bool`

HasNotifyOncePerEmail returns a boolean if a field has been set.

### SetNotifyOncePerEmailNil

`func (o *WebhookChanges) SetNotifyOncePerEmailNil(b bool)`

 SetNotifyOncePerEmailNil sets the value for NotifyOncePerEmail to be an explicit nil

### UnsetNotifyOncePerEmail
`func (o *WebhookChanges) UnsetNotifyOncePerEmail()`

UnsetNotifyOncePerEmail ensures that no value is present for NotifyOncePerEmail, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


