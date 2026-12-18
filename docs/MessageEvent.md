# MessageEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**EventType**](EventType.md) |  | 
**Date** | **time.Time** | UTC time at which the event was recorded. | 
**NextTryOn** | Pointer to **NullableTime** | UTC time at which a temporarily failed delivery will be retried. | [optional] 
**Message** | Pointer to **string** | Error or bounce detail when the event includes one. | [optional] 
**To** | Pointer to **string** | Recipient address associated with the event. | [optional] 
**MessageCategory** | Pointer to [**EventMessageCategory**](EventMessageCategory.md) |  | [optional] 
**IpAddress** | Pointer to **string** | Sending IP address, when the event records one. | [optional] 
**PoolName** | Pointer to **string** | Name of the sending pool, when the event records one. | [optional] 

## Methods

### NewMessageEvent

`func NewMessageEvent(type_ EventType, date time.Time, ) *MessageEvent`

NewMessageEvent instantiates a new MessageEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMessageEventWithDefaults

`func NewMessageEventWithDefaults() *MessageEvent`

NewMessageEventWithDefaults instantiates a new MessageEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *MessageEvent) GetType() EventType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MessageEvent) GetTypeOk() (*EventType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MessageEvent) SetType(v EventType)`

SetType sets Type field to given value.


### GetDate

`func (o *MessageEvent) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *MessageEvent) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *MessageEvent) SetDate(v time.Time)`

SetDate sets Date field to given value.


### GetNextTryOn

`func (o *MessageEvent) GetNextTryOn() time.Time`

GetNextTryOn returns the NextTryOn field if non-nil, zero value otherwise.

### GetNextTryOnOk

`func (o *MessageEvent) GetNextTryOnOk() (*time.Time, bool)`

GetNextTryOnOk returns a tuple with the NextTryOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextTryOn

`func (o *MessageEvent) SetNextTryOn(v time.Time)`

SetNextTryOn sets NextTryOn field to given value.

### HasNextTryOn

`func (o *MessageEvent) HasNextTryOn() bool`

HasNextTryOn returns a boolean if a field has been set.

### SetNextTryOnNil

`func (o *MessageEvent) SetNextTryOnNil(b bool)`

 SetNextTryOnNil sets the value for NextTryOn to be an explicit nil

### UnsetNextTryOn
`func (o *MessageEvent) UnsetNextTryOn()`

UnsetNextTryOn ensures that no value is present for NextTryOn, not even an explicit nil
### GetMessage

`func (o *MessageEvent) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *MessageEvent) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *MessageEvent) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *MessageEvent) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetTo

`func (o *MessageEvent) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *MessageEvent) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *MessageEvent) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *MessageEvent) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetMessageCategory

`func (o *MessageEvent) GetMessageCategory() EventMessageCategory`

GetMessageCategory returns the MessageCategory field if non-nil, zero value otherwise.

### GetMessageCategoryOk

`func (o *MessageEvent) GetMessageCategoryOk() (*EventMessageCategory, bool)`

GetMessageCategoryOk returns a tuple with the MessageCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageCategory

`func (o *MessageEvent) SetMessageCategory(v EventMessageCategory)`

SetMessageCategory sets MessageCategory field to given value.

### HasMessageCategory

`func (o *MessageEvent) HasMessageCategory() bool`

HasMessageCategory returns a boolean if a field has been set.

### GetIpAddress

`func (o *MessageEvent) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *MessageEvent) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *MessageEvent) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *MessageEvent) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetPoolName

`func (o *MessageEvent) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *MessageEvent) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *MessageEvent) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.

### HasPoolName

`func (o *MessageEvent) HasPoolName() bool`

HasPoolName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


