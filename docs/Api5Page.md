# Api5Page

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limit** | **int32** |  | 
**Offset** | **int32** |  | 
**HasMore** | **bool** |  | 
**Total** | Pointer to **int32** |  | [optional] 

## Methods

### NewApi5Page

`func NewApi5Page(limit int32, offset int32, hasMore bool, ) *Api5Page`

NewApi5Page instantiates a new Api5Page object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApi5PageWithDefaults

`func NewApi5PageWithDefaults() *Api5Page`

NewApi5PageWithDefaults instantiates a new Api5Page object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimit

`func (o *Api5Page) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *Api5Page) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *Api5Page) SetLimit(v int32)`

SetLimit sets Limit field to given value.


### GetOffset

`func (o *Api5Page) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *Api5Page) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *Api5Page) SetOffset(v int32)`

SetOffset sets Offset field to given value.


### GetHasMore

`func (o *Api5Page) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *Api5Page) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *Api5Page) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetTotal

`func (o *Api5Page) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *Api5Page) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *Api5Page) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *Api5Page) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


