# EmailMergeField

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The field&#39;s name, as the content uses it between braces, e.g. firstname for {firstname}. | 
**Value** | Pointer to **string** | The value put in its place. | [optional] 

## Methods

### NewEmailMergeField

`func NewEmailMergeField(name string, ) *EmailMergeField`

NewEmailMergeField instantiates a new EmailMergeField object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailMergeFieldWithDefaults

`func NewEmailMergeFieldWithDefaults() *EmailMergeField`

NewEmailMergeFieldWithDefaults instantiates a new EmailMergeField object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EmailMergeField) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EmailMergeField) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EmailMergeField) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *EmailMergeField) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *EmailMergeField) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *EmailMergeField) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *EmailMergeField) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


