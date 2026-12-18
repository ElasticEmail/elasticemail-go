# VerificationFileStart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier used to poll the verification file. | 
**State** | [**VerificationFileState**](VerificationFileState.md) |  | 

## Methods

### NewVerificationFileStart

`func NewVerificationFileStart(id string, state VerificationFileState, ) *VerificationFileStart`

NewVerificationFileStart instantiates a new VerificationFileStart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerificationFileStartWithDefaults

`func NewVerificationFileStartWithDefaults() *VerificationFileStart`

NewVerificationFileStartWithDefaults instantiates a new VerificationFileStart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VerificationFileStart) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VerificationFileStart) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VerificationFileStart) SetId(v string)`

SetId sets Id field to given value.


### GetState

`func (o *VerificationFileStart) GetState() VerificationFileState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *VerificationFileStart) GetStateOk() (*VerificationFileState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *VerificationFileStart) SetState(v VerificationFileState)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


