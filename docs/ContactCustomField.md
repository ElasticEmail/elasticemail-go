# ContactCustomField

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The field&#39;s name. | 
**Value** | Pointer to **string** | The contact&#39;s value for the field, as text. | [optional] 

## Methods

### NewContactCustomField

`func NewContactCustomField(name string, ) *ContactCustomField`

NewContactCustomField instantiates a new ContactCustomField object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactCustomFieldWithDefaults

`func NewContactCustomFieldWithDefaults() *ContactCustomField`

NewContactCustomFieldWithDefaults instantiates a new ContactCustomField object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ContactCustomField) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ContactCustomField) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ContactCustomField) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *ContactCustomField) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ContactCustomField) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ContactCustomField) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ContactCustomField) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


