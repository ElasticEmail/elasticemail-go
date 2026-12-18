# EmailRecipientFailure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | **string** | The recipient&#39;s address. | 
**Reason** | [**EmailFailureReason**](EmailFailureReason.md) |  | 
**Error** | Pointer to **string** | The explanation Elastic Email recorded, when there is one. | [optional] 

## Methods

### NewEmailRecipientFailure

`func NewEmailRecipientFailure(address string, reason EmailFailureReason, ) *EmailRecipientFailure`

NewEmailRecipientFailure instantiates a new EmailRecipientFailure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailRecipientFailureWithDefaults

`func NewEmailRecipientFailureWithDefaults() *EmailRecipientFailure`

NewEmailRecipientFailureWithDefaults instantiates a new EmailRecipientFailure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *EmailRecipientFailure) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *EmailRecipientFailure) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *EmailRecipientFailure) SetAddress(v string)`

SetAddress sets Address field to given value.


### GetReason

`func (o *EmailRecipientFailure) GetReason() EmailFailureReason`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *EmailRecipientFailure) GetReasonOk() (*EmailFailureReason, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *EmailRecipientFailure) SetReason(v EmailFailureReason)`

SetReason sets Reason field to given value.


### GetError

`func (o *EmailRecipientFailure) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *EmailRecipientFailure) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *EmailRecipientFailure) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *EmailRecipientFailure) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


