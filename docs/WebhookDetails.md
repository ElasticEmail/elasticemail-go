# WebhookDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier of the webhook, a UUID, used in its path and sent with every signed notification as X-ElasticEmail-Webhook-Id. | 
**Name** | Pointer to **string** | Name the webhook is listed under, when it was given one. | [optional] 
**Url** | **string** | Endpoint the notifications are sent to. | 
**IsEnabled** | **bool** | Whether notifications are sent. A disabled webhook keeps its settings and sends nothing. | 
**Events** | [**WebhookEvents**](WebhookEvents.md) |  | 
**NotifyOncePerEmail** | **bool** | Whether only the first occurrence of each event is sent for an email, rather than every occurrence. | 
**SigningEnabled** | **bool** | Whether every request carries an HMAC-SHA256 signature made with the webhook&#39;s signing secret. Chosen when the webhook is added and cannot be changed. | 
**DeliveryMethod** | [**WebhookDelivery**](WebhookDelivery.md) |  | 
**SigningSecret** | Pointer to **string** | Secret the signatures are made with. Present only in the response that adds a signed webhook and in the one that rotates its secret, and never returned again: store it when it is returned. | [optional] 
**CreatedAt** | Pointer to **NullableTime** | When the webhook was added, when known. | [optional] 
**UpdatedAt** | Pointer to **NullableTime** | When the webhook was last changed, when it has been. | [optional] 

## Methods

### NewWebhookDetails

`func NewWebhookDetails(id string, url string, isEnabled bool, events WebhookEvents, notifyOncePerEmail bool, signingEnabled bool, deliveryMethod WebhookDelivery, ) *WebhookDetails`

NewWebhookDetails instantiates a new WebhookDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookDetailsWithDefaults

`func NewWebhookDetailsWithDefaults() *WebhookDetails`

NewWebhookDetailsWithDefaults instantiates a new WebhookDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WebhookDetails) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WebhookDetails) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WebhookDetails) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *WebhookDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WebhookDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WebhookDetails) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WebhookDetails) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUrl

`func (o *WebhookDetails) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *WebhookDetails) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *WebhookDetails) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetIsEnabled

`func (o *WebhookDetails) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *WebhookDetails) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *WebhookDetails) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetEvents

`func (o *WebhookDetails) GetEvents() WebhookEvents`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *WebhookDetails) GetEventsOk() (*WebhookEvents, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *WebhookDetails) SetEvents(v WebhookEvents)`

SetEvents sets Events field to given value.


### GetNotifyOncePerEmail

`func (o *WebhookDetails) GetNotifyOncePerEmail() bool`

GetNotifyOncePerEmail returns the NotifyOncePerEmail field if non-nil, zero value otherwise.

### GetNotifyOncePerEmailOk

`func (o *WebhookDetails) GetNotifyOncePerEmailOk() (*bool, bool)`

GetNotifyOncePerEmailOk returns a tuple with the NotifyOncePerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOncePerEmail

`func (o *WebhookDetails) SetNotifyOncePerEmail(v bool)`

SetNotifyOncePerEmail sets NotifyOncePerEmail field to given value.


### GetSigningEnabled

`func (o *WebhookDetails) GetSigningEnabled() bool`

GetSigningEnabled returns the SigningEnabled field if non-nil, zero value otherwise.

### GetSigningEnabledOk

`func (o *WebhookDetails) GetSigningEnabledOk() (*bool, bool)`

GetSigningEnabledOk returns a tuple with the SigningEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigningEnabled

`func (o *WebhookDetails) SetSigningEnabled(v bool)`

SetSigningEnabled sets SigningEnabled field to given value.


### GetDeliveryMethod

`func (o *WebhookDetails) GetDeliveryMethod() WebhookDelivery`

GetDeliveryMethod returns the DeliveryMethod field if non-nil, zero value otherwise.

### GetDeliveryMethodOk

`func (o *WebhookDetails) GetDeliveryMethodOk() (*WebhookDelivery, bool)`

GetDeliveryMethodOk returns a tuple with the DeliveryMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryMethod

`func (o *WebhookDetails) SetDeliveryMethod(v WebhookDelivery)`

SetDeliveryMethod sets DeliveryMethod field to given value.


### GetSigningSecret

`func (o *WebhookDetails) GetSigningSecret() string`

GetSigningSecret returns the SigningSecret field if non-nil, zero value otherwise.

### GetSigningSecretOk

`func (o *WebhookDetails) GetSigningSecretOk() (*string, bool)`

GetSigningSecretOk returns a tuple with the SigningSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSigningSecret

`func (o *WebhookDetails) SetSigningSecret(v string)`

SetSigningSecret sets SigningSecret field to given value.

### HasSigningSecret

`func (o *WebhookDetails) HasSigningSecret() bool`

HasSigningSecret returns a boolean if a field has been set.

### GetCreatedAt

`func (o *WebhookDetails) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *WebhookDetails) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *WebhookDetails) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *WebhookDetails) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *WebhookDetails) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *WebhookDetails) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetUpdatedAt

`func (o *WebhookDetails) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *WebhookDetails) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *WebhookDetails) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *WebhookDetails) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### SetUpdatedAtNil

`func (o *WebhookDetails) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *WebhookDetails) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


