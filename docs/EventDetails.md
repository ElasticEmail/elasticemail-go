# EventDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | **string** | Transaction identifier of the send that produced this event. | 
**MessageId** | **string** | Message identifier for the recipient that produced this event. | 
**From** | **string** | Sender email address, when retained in the delivery log. | 
**To** | **string** | Recipient email address, when retained in the delivery log. | 
**Subject** | **string** | Email subject, when retained in the delivery log. | 
**Type** | [**EventType**](EventType.md) |  | 
**Date** | **time.Time** | UTC timestamp at which the event was recorded. | 
**ChannelName** | **string** | Name of the channel that sent the message, when one was recorded. | 
**MessageCategory** | Pointer to [**EventMessageCategory**](EventMessageCategory.md) |  | [optional] 
**NextTryOn** | Pointer to **NullableTime** | UTC timestamp at which a temporarily failed delivery will be retried. | [optional] 
**Message** | **string** | Error or bounce detail, when the event includes one. | 
**IpAddress** | **string** | Sending IP address, when the event records one. | 
**PoolName** | **string** | Name of the sending IP pool, when the event records one. | 

## Methods

### NewEventDetails

`func NewEventDetails(transactionId string, messageId string, from string, to string, subject string, type_ EventType, date time.Time, channelName string, message string, ipAddress string, poolName string, ) *EventDetails`

NewEventDetails instantiates a new EventDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventDetailsWithDefaults

`func NewEventDetailsWithDefaults() *EventDetails`

NewEventDetailsWithDefaults instantiates a new EventDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *EventDetails) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *EventDetails) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *EventDetails) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.


### GetMessageId

`func (o *EventDetails) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *EventDetails) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *EventDetails) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.


### GetFrom

`func (o *EventDetails) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *EventDetails) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *EventDetails) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *EventDetails) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *EventDetails) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *EventDetails) SetTo(v string)`

SetTo sets To field to given value.


### GetSubject

`func (o *EventDetails) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *EventDetails) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *EventDetails) SetSubject(v string)`

SetSubject sets Subject field to given value.


### GetType

`func (o *EventDetails) GetType() EventType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventDetails) GetTypeOk() (*EventType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventDetails) SetType(v EventType)`

SetType sets Type field to given value.


### GetDate

`func (o *EventDetails) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *EventDetails) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *EventDetails) SetDate(v time.Time)`

SetDate sets Date field to given value.


### GetChannelName

`func (o *EventDetails) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *EventDetails) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *EventDetails) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.


### GetMessageCategory

`func (o *EventDetails) GetMessageCategory() EventMessageCategory`

GetMessageCategory returns the MessageCategory field if non-nil, zero value otherwise.

### GetMessageCategoryOk

`func (o *EventDetails) GetMessageCategoryOk() (*EventMessageCategory, bool)`

GetMessageCategoryOk returns a tuple with the MessageCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageCategory

`func (o *EventDetails) SetMessageCategory(v EventMessageCategory)`

SetMessageCategory sets MessageCategory field to given value.

### HasMessageCategory

`func (o *EventDetails) HasMessageCategory() bool`

HasMessageCategory returns a boolean if a field has been set.

### GetNextTryOn

`func (o *EventDetails) GetNextTryOn() time.Time`

GetNextTryOn returns the NextTryOn field if non-nil, zero value otherwise.

### GetNextTryOnOk

`func (o *EventDetails) GetNextTryOnOk() (*time.Time, bool)`

GetNextTryOnOk returns a tuple with the NextTryOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextTryOn

`func (o *EventDetails) SetNextTryOn(v time.Time)`

SetNextTryOn sets NextTryOn field to given value.

### HasNextTryOn

`func (o *EventDetails) HasNextTryOn() bool`

HasNextTryOn returns a boolean if a field has been set.

### SetNextTryOnNil

`func (o *EventDetails) SetNextTryOnNil(b bool)`

 SetNextTryOnNil sets the value for NextTryOn to be an explicit nil

### UnsetNextTryOn
`func (o *EventDetails) UnsetNextTryOn()`

UnsetNextTryOn ensures that no value is present for NextTryOn, not even an explicit nil
### GetMessage

`func (o *EventDetails) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *EventDetails) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *EventDetails) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetIpAddress

`func (o *EventDetails) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *EventDetails) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *EventDetails) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.


### GetPoolName

`func (o *EventDetails) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *EventDetails) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *EventDetails) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


