# EventHorizon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HistoryComplete** | **bool** | True when delivery reached a final outcome. False while delivery is pending or when the log partition is no longer retained. | 
**Detail** | Pointer to **string** | Why the history is not final yet or why earlier history cannot be returned. | [optional] 

## Methods

### NewEventHorizon

`func NewEventHorizon(historyComplete bool, ) *EventHorizon`

NewEventHorizon instantiates a new EventHorizon object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventHorizonWithDefaults

`func NewEventHorizonWithDefaults() *EventHorizon`

NewEventHorizonWithDefaults instantiates a new EventHorizon object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHistoryComplete

`func (o *EventHorizon) GetHistoryComplete() bool`

GetHistoryComplete returns the HistoryComplete field if non-nil, zero value otherwise.

### GetHistoryCompleteOk

`func (o *EventHorizon) GetHistoryCompleteOk() (*bool, bool)`

GetHistoryCompleteOk returns a tuple with the HistoryComplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistoryComplete

`func (o *EventHorizon) SetHistoryComplete(v bool)`

SetHistoryComplete sets HistoryComplete field to given value.


### GetDetail

`func (o *EventHorizon) GetDetail() string`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *EventHorizon) GetDetailOk() (*string, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *EventHorizon) SetDetail(v string)`

SetDetail sets Detail field to given value.

### HasDetail

`func (o *EventHorizon) HasDetail() bool`

HasDetail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


