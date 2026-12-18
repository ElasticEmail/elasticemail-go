# SegmentDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The segment&#39;s name, unique among the account&#39;s lists and segments. | 
**Rule** | **string** | The rule that selects the segment&#39;s contacts. The built-in segment &#39;All Contacts&#39; has the rule All, which selects every contact. | 

## Methods

### NewSegmentDetails

`func NewSegmentDetails(name string, rule string, ) *SegmentDetails`

NewSegmentDetails instantiates a new SegmentDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSegmentDetailsWithDefaults

`func NewSegmentDetailsWithDefaults() *SegmentDetails`

NewSegmentDetailsWithDefaults instantiates a new SegmentDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SegmentDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SegmentDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SegmentDetails) SetName(v string)`

SetName sets Name field to given value.


### GetRule

`func (o *SegmentDetails) GetRule() string`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *SegmentDetails) GetRuleOk() (*string, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *SegmentDetails) SetRule(v string)`

SetRule sets Rule field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


