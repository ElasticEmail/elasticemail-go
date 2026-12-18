# SegmentChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New name, as for a new segment. Left out or null keeps the current one; a blank name is refused. | [optional] 
**Rule** | Pointer to **string** | New rule, as for a new segment. Left out or null keeps the current one; a blank rule is refused. | [optional] 

## Methods

### NewSegmentChanges

`func NewSegmentChanges() *SegmentChanges`

NewSegmentChanges instantiates a new SegmentChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSegmentChangesWithDefaults

`func NewSegmentChangesWithDefaults() *SegmentChanges`

NewSegmentChangesWithDefaults instantiates a new SegmentChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SegmentChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SegmentChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SegmentChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SegmentChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRule

`func (o *SegmentChanges) GetRule() string`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *SegmentChanges) GetRuleOk() (*string, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *SegmentChanges) SetRule(v string)`

SetRule sets Rule field to given value.

### HasRule

`func (o *SegmentChanges) HasRule() bool`

HasRule returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


