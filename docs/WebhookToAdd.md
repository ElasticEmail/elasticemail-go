# WebhookToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name to list the webhook under, at most 150 characters. | 
**Url** | **string** | Absolute http or https URL of the endpoint to notify, at most 200 characters, as final (redirects are not followed for PostJson or signed webhooks). It must lead to a public internet address, not a private, loopback or other internal one. It must answer a test notification with a 2xx status before the webhook is added (401 or 403 also, for a signed webhook), and no other webhook on the account may use it. | 
**Events** | Pointer to [**WebhookEventsToAdd**](WebhookEventsToAdd.md) |  | [optional] 
**NotifyOncePerEmail** | Pointer to **NullableBool** | Whether to send only the first occurrence of each event for an email, rather than every occurrence. Defaults to false. | [optional] 
**SigningEnabled** | Pointer to **NullableBool** | Whether to sign every request with HMAC-SHA256, so the endpoint can check that it came from Elastic Email; Add Webhook describes how to verify it. The secret is returned once, in this operation&#39;s response. Defaults to false. Cannot be changed after the webhook is added. | [optional] 
**DeliveryMethod** | Pointer to [**WebhookDelivery**](WebhookDelivery.md) |  | [optional] 

## Methods

### NewWebhookToAdd

`func NewWebhookToAdd(name string, url string, ) *WebhookToAdd`

NewWebhookToAdd instantiates a new WebhookToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookToAddWithDefaults

`func NewWebhookToAddWithDefaults() *WebhookToAdd`

NewWebhookToAddWithDefaults instantiates a new WebhookToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *WebhookToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WebhookToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WebhookToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetUrl

`func (o *WebhookToAdd) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *WebhookToAdd) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *WebhookToAdd) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetEvents

`func (o *WebhookToAdd) GetEvents() WebhookEventsToAdd`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *WebhookToAdd) GetEventsOk() (*WebhookEventsToAdd, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *WebhookToAdd) SetEvents(v WebhookEventsToAdd)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *WebhookToAdd) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetNotifyOncePerEmail

`func (o *WebhookToAdd) GetNotifyOncePerEmail() bool`

GetNotifyOncePerEmail returns the NotifyOncePerEmail field if non-nil, zero value otherwise.

### GetNotifyOncePerEmailOk

`func (o *WebhookToAdd) GetNotifyOncePerEmailOk() (*bool, bool)`

GetNotifyOncePerEmailOk returns a tuple with the NotifyOncePerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOncePerEmail

`func (o *WebhookToAdd) SetNotifyOncePerEmail(v bool)`

SetNotifyOncePerEmail sets NotifyOncePerEmail field to given value.

### HasNotifyOncePerEmail

`func (o *WebhookToAdd) HasNotifyOncePerEmail() bool`

HasNotifyOncePerEmail returns a boolean if a field has been set.

### SetNotifyOncePerEmailNil

`func (o *WebhookToAdd) SetNotifyOncePerEmailNil(b bool)`

 SetNotifyOncePerEmailNil sets the value for NotifyOncePerEmail to be an explicit nil

### UnsetNotifyOncePerEmail
`func (o *WebhookToAdd) UnsetNotifyOncePerEmail()`

UnsetNotifyOncePerEmail ensures that no value is present for NotifyOncePerEmail, not even an explicit nil
### GetSigningEnabled

`func (o *WebhookToAdd) GetSigningEnabled() bool`

GetSigningEnabled returns the SigningEnabled field if non-nil, zero value otherwise.

### GetSigningEnabledOk

`func (o *WebhookToAdd) GetSigningEnabledOk() (*bool, bool)`

GetSigningEnabledOk returns a tuple with the SigningEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigningEnabled

`func (o *WebhookToAdd) SetSigningEnabled(v bool)`

SetSigningEnabled sets SigningEnabled field to given value.

### HasSigningEnabled

`func (o *WebhookToAdd) HasSigningEnabled() bool`

HasSigningEnabled returns a boolean if a field has been set.

### SetSigningEnabledNil

`func (o *WebhookToAdd) SetSigningEnabledNil(b bool)`

 SetSigningEnabledNil sets the value for SigningEnabled to be an explicit nil

### UnsetSigningEnabled
`func (o *WebhookToAdd) UnsetSigningEnabled()`

UnsetSigningEnabled ensures that no value is present for SigningEnabled, not even an explicit nil
### GetDeliveryMethod

`func (o *WebhookToAdd) GetDeliveryMethod() WebhookDelivery`

GetDeliveryMethod returns the DeliveryMethod field if non-nil, zero value otherwise.

### GetDeliveryMethodOk

`func (o *WebhookToAdd) GetDeliveryMethodOk() (*WebhookDelivery, bool)`

GetDeliveryMethodOk returns a tuple with the DeliveryMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryMethod

`func (o *WebhookToAdd) SetDeliveryMethod(v WebhookDelivery)`

SetDeliveryMethod sets DeliveryMethod field to given value.

### HasDeliveryMethod

`func (o *WebhookToAdd) HasDeliveryMethod() bool`

HasDeliveryMethod returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


