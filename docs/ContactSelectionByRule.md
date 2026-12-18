# ContactSelectionByRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rule** | **string** | The rule that selects the contacts, with at least one complete condition (a field, an operator and a value), such as Status &#x3D; Active. | 

## Methods

### NewContactSelectionByRule

`func NewContactSelectionByRule(rule string, ) *ContactSelectionByRule`

NewContactSelectionByRule instantiates a new ContactSelectionByRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactSelectionByRuleWithDefaults

`func NewContactSelectionByRuleWithDefaults() *ContactSelectionByRule`

NewContactSelectionByRuleWithDefaults instantiates a new ContactSelectionByRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRule

`func (o *ContactSelectionByRule) GetRule() string`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *ContactSelectionByRule) GetRuleOk() (*string, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *ContactSelectionByRule) SetRule(v string)`

SetRule sets Rule field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


