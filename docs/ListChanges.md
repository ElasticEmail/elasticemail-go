# ListChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New name, as for a new list. Left out or null keeps the current one; a blank name is refused. A list cannot be renamed while a segment&#39;s rule names it, nor to a name that differs from its own only in letter case. | [optional] 
**AllowUnsubscribe** | Pointer to **NullableBool** | Whether the unsubscribe page lets a recipient leave only this list. Left out or null keeps the current value. | [optional] 

## Methods

### NewListChanges

`func NewListChanges() *ListChanges`

NewListChanges instantiates a new ListChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListChangesWithDefaults

`func NewListChangesWithDefaults() *ListChanges`

NewListChangesWithDefaults instantiates a new ListChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ListChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ListChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetAllowUnsubscribe

`func (o *ListChanges) GetAllowUnsubscribe() bool`

GetAllowUnsubscribe returns the AllowUnsubscribe field if non-nil, zero value otherwise.

### GetAllowUnsubscribeOk

`func (o *ListChanges) GetAllowUnsubscribeOk() (*bool, bool)`

GetAllowUnsubscribeOk returns a tuple with the AllowUnsubscribe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsubscribe

`func (o *ListChanges) SetAllowUnsubscribe(v bool)`

SetAllowUnsubscribe sets AllowUnsubscribe field to given value.

### HasAllowUnsubscribe

`func (o *ListChanges) HasAllowUnsubscribe() bool`

HasAllowUnsubscribe returns a boolean if a field has been set.

### SetAllowUnsubscribeNil

`func (o *ListChanges) SetAllowUnsubscribeNil(b bool)`

 SetAllowUnsubscribeNil sets the value for AllowUnsubscribe to be an explicit nil

### UnsetAllowUnsubscribe
`func (o *ListChanges) UnsetAllowUnsubscribe()`

UnsetAllowUnsubscribe ensures that no value is present for AllowUnsubscribe, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


