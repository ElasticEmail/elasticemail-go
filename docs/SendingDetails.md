# SendingDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeliveryReason** | Pointer to **string** | Why your clients are receiving your emails. | [optional] 
**Smtp** | Pointer to **string** | Address of SMTP server. | [optional] 
**SmtpAlternative** | Pointer to **string** | Address of alternative SMTP server. | [optional] 
**DailySendLimit** | Pointer to **int32** | Amount of emails Account can send daily | [optional] 
**LinkTracking** | Pointer to **bool** | True, if you have enabled link tracking. Otherwise, false | [optional] 
**ContentTransferEncoding** | Pointer to **string** | Type of content encoding | [optional] 

## Methods

### NewSendingDetails

`func NewSendingDetails() *SendingDetails`

NewSendingDetails instantiates a new SendingDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendingDetailsWithDefaults

`func NewSendingDetailsWithDefaults() *SendingDetails`

NewSendingDetailsWithDefaults instantiates a new SendingDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeliveryReason

`func (o *SendingDetails) GetDeliveryReason() string`

GetDeliveryReason returns the DeliveryReason field if non-nil, zero value otherwise.

### GetDeliveryReasonOk

`func (o *SendingDetails) GetDeliveryReasonOk() (*string, bool)`

GetDeliveryReasonOk returns a tuple with the DeliveryReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryReason

`func (o *SendingDetails) SetDeliveryReason(v string)`

SetDeliveryReason sets DeliveryReason field to given value.

### HasDeliveryReason

`func (o *SendingDetails) HasDeliveryReason() bool`

HasDeliveryReason returns a boolean if a field has been set.

### GetSmtp

`func (o *SendingDetails) GetSmtp() string`

GetSmtp returns the Smtp field if non-nil, zero value otherwise.

### GetSmtpOk

`func (o *SendingDetails) GetSmtpOk() (*string, bool)`

GetSmtpOk returns a tuple with the Smtp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtp

`func (o *SendingDetails) SetSmtp(v string)`

SetSmtp sets Smtp field to given value.

### HasSmtp

`func (o *SendingDetails) HasSmtp() bool`

HasSmtp returns a boolean if a field has been set.

### GetSmtpAlternative

`func (o *SendingDetails) GetSmtpAlternative() string`

GetSmtpAlternative returns the SmtpAlternative field if non-nil, zero value otherwise.

### GetSmtpAlternativeOk

`func (o *SendingDetails) GetSmtpAlternativeOk() (*string, bool)`

GetSmtpAlternativeOk returns a tuple with the SmtpAlternative field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpAlternative

`func (o *SendingDetails) SetSmtpAlternative(v string)`

SetSmtpAlternative sets SmtpAlternative field to given value.

### HasSmtpAlternative

`func (o *SendingDetails) HasSmtpAlternative() bool`

HasSmtpAlternative returns a boolean if a field has been set.

### GetDailySendLimit

`func (o *SendingDetails) GetDailySendLimit() int32`

GetDailySendLimit returns the DailySendLimit field if non-nil, zero value otherwise.

### GetDailySendLimitOk

`func (o *SendingDetails) GetDailySendLimitOk() (*int32, bool)`

GetDailySendLimitOk returns a tuple with the DailySendLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDailySendLimit

`func (o *SendingDetails) SetDailySendLimit(v int32)`

SetDailySendLimit sets DailySendLimit field to given value.

### HasDailySendLimit

`func (o *SendingDetails) HasDailySendLimit() bool`

HasDailySendLimit returns a boolean if a field has been set.

### GetLinkTracking

`func (o *SendingDetails) GetLinkTracking() bool`

GetLinkTracking returns the LinkTracking field if non-nil, zero value otherwise.

### GetLinkTrackingOk

`func (o *SendingDetails) GetLinkTrackingOk() (*bool, bool)`

GetLinkTrackingOk returns a tuple with the LinkTracking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkTracking

`func (o *SendingDetails) SetLinkTracking(v bool)`

SetLinkTracking sets LinkTracking field to given value.

### HasLinkTracking

`func (o *SendingDetails) HasLinkTracking() bool`

HasLinkTracking returns a boolean if a field has been set.

### GetContentTransferEncoding

`func (o *SendingDetails) GetContentTransferEncoding() string`

GetContentTransferEncoding returns the ContentTransferEncoding field if non-nil, zero value otherwise.

### GetContentTransferEncodingOk

`func (o *SendingDetails) GetContentTransferEncodingOk() (*string, bool)`

GetContentTransferEncodingOk returns a tuple with the ContentTransferEncoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentTransferEncoding

`func (o *SendingDetails) SetContentTransferEncoding(v string)`

SetContentTransferEncoding sets ContentTransferEncoding field to given value.

### HasContentTransferEncoding

`func (o *SendingDetails) HasContentTransferEncoding() bool`

HasContentTransferEncoding returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


