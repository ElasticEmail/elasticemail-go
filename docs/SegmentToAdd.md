# SegmentToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name for the segment, at most 128 characters, without a slash, backslash, newline or tab. It must not be the name of another list or segment on the account, nor &#39;All Contacts&#39;, the built-in segment of every contact. | 
**Rule** | **string** | Rule that selects the segment&#39;s contacts, with at least one complete condition, such as Status &#x3D; Active. Help with rules: https://help.elasticemail.com/en/articles/5162182-segment-rules | 

## Methods

### NewSegmentToAdd

`func NewSegmentToAdd(name string, rule string, ) *SegmentToAdd`

NewSegmentToAdd instantiates a new SegmentToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSegmentToAddWithDefaults

`func NewSegmentToAddWithDefaults() *SegmentToAdd`

NewSegmentToAddWithDefaults instantiates a new SegmentToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SegmentToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SegmentToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SegmentToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetRule

`func (o *SegmentToAdd) GetRule() string`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *SegmentToAdd) GetRuleOk() (*string, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *SegmentToAdd) SetRule(v string)`

SetRule sets Rule field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


