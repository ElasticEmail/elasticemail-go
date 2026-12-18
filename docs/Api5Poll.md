# Api5Poll

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Operation** | [**Api5Operation**](Api5Operation.md) |  | 
**AfterSeconds** | **int32** |  | 
**MaxAttempts** | **int32** |  | 
**UntilState** | Pointer to [**Api5State**](Api5State.md) |  | [optional] 

## Methods

### NewApi5Poll

`func NewApi5Poll(operation Api5Operation, afterSeconds int32, maxAttempts int32, ) *Api5Poll`

NewApi5Poll instantiates a new Api5Poll object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApi5PollWithDefaults

`func NewApi5PollWithDefaults() *Api5Poll`

NewApi5PollWithDefaults instantiates a new Api5Poll object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperation

`func (o *Api5Poll) GetOperation() Api5Operation`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *Api5Poll) GetOperationOk() (*Api5Operation, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *Api5Poll) SetOperation(v Api5Operation)`

SetOperation sets Operation field to given value.


### GetAfterSeconds

`func (o *Api5Poll) GetAfterSeconds() int32`

GetAfterSeconds returns the AfterSeconds field if non-nil, zero value otherwise.

### GetAfterSecondsOk

`func (o *Api5Poll) GetAfterSecondsOk() (*int32, bool)`

GetAfterSecondsOk returns a tuple with the AfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfterSeconds

`func (o *Api5Poll) SetAfterSeconds(v int32)`

SetAfterSeconds sets AfterSeconds field to given value.


### GetMaxAttempts

`func (o *Api5Poll) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *Api5Poll) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *Api5Poll) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.


### GetUntilState

`func (o *Api5Poll) GetUntilState() Api5State`

GetUntilState returns the UntilState field if non-nil, zero value otherwise.

### GetUntilStateOk

`func (o *Api5Poll) GetUntilStateOk() (*Api5State, bool)`

GetUntilStateOk returns a tuple with the UntilState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntilState

`func (o *Api5Poll) SetUntilState(v Api5State)`

SetUntilState sets UntilState field to given value.

### HasUntilState

`func (o *Api5Poll) HasUntilState() bool`

HasUntilState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


