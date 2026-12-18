# ListContactRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rule** | **string** | Rule that selects the contacts, with at least one complete condition, such as Status &#x3D; Active. Help with rules: https://help.elasticemail.com/en/articles/5162182-segment-rules | 

## Methods

### NewListContactRule

`func NewListContactRule(rule string, ) *ListContactRule`

NewListContactRule instantiates a new ListContactRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListContactRuleWithDefaults

`func NewListContactRuleWithDefaults() *ListContactRule`

NewListContactRuleWithDefaults instantiates a new ListContactRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRule

`func (o *ListContactRule) GetRule() string`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *ListContactRule) GetRuleOk() (*string, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *ListContactRule) SetRule(v string)`

SetRule sets Rule field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


