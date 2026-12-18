# MessageEventHistory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MessageId** | **string** | The message identifier that was read. | 
**TransactionId** | Pointer to **string** | The transaction that sent this message, when retained event records identify it. | [optional] 
**Events** | [**[]MessageEvent**](MessageEvent.md) | Every retained public event for this recipient, in chronological order. | 
**EventHorizon** | [**EventHorizon**](EventHorizon.md) |  | 

## Methods

### NewMessageEventHistory

`func NewMessageEventHistory(messageId string, events []MessageEvent, eventHorizon EventHorizon, ) *MessageEventHistory`

NewMessageEventHistory instantiates a new MessageEventHistory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMessageEventHistoryWithDefaults

`func NewMessageEventHistoryWithDefaults() *MessageEventHistory`

NewMessageEventHistoryWithDefaults instantiates a new MessageEventHistory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessageId

`func (o *MessageEventHistory) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *MessageEventHistory) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *MessageEventHistory) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.


### GetTransactionId

`func (o *MessageEventHistory) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *MessageEventHistory) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *MessageEventHistory) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *MessageEventHistory) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.

### GetEvents

`func (o *MessageEventHistory) GetEvents() []MessageEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *MessageEventHistory) GetEventsOk() (*[]MessageEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *MessageEventHistory) SetEvents(v []MessageEvent)`

SetEvents sets Events field to given value.


### GetEventHorizon

`func (o *MessageEventHistory) GetEventHorizon() EventHorizon`

GetEventHorizon returns the EventHorizon field if non-nil, zero value otherwise.

### GetEventHorizonOk

`func (o *MessageEventHistory) GetEventHorizonOk() (*EventHorizon, bool)`

GetEventHorizonOk returns a tuple with the EventHorizon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventHorizon

`func (o *MessageEventHistory) SetEventHorizon(v EventHorizon)`

SetEventHorizon sets EventHorizon field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


