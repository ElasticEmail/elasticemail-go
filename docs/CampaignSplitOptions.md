# CampaignSplitOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OptimizeFor** | Pointer to [**CampaignSplitOptimization**](CampaignSplitOptimization.md) |  | [optional] 
**OptimizePeriodMinutes** | Pointer to **NullableInt32** | Minutes to measure variants before choosing the winner. | [optional] 

## Methods

### NewCampaignSplitOptions

`func NewCampaignSplitOptions() *CampaignSplitOptions`

NewCampaignSplitOptions instantiates a new CampaignSplitOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignSplitOptionsWithDefaults

`func NewCampaignSplitOptionsWithDefaults() *CampaignSplitOptions`

NewCampaignSplitOptionsWithDefaults instantiates a new CampaignSplitOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOptimizeFor

`func (o *CampaignSplitOptions) GetOptimizeFor() CampaignSplitOptimization`

GetOptimizeFor returns the OptimizeFor field if non-nil, zero value otherwise.

### GetOptimizeForOk

`func (o *CampaignSplitOptions) GetOptimizeForOk() (*CampaignSplitOptimization, bool)`

GetOptimizeForOk returns a tuple with the OptimizeFor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizeFor

`func (o *CampaignSplitOptions) SetOptimizeFor(v CampaignSplitOptimization)`

SetOptimizeFor sets OptimizeFor field to given value.

### HasOptimizeFor

`func (o *CampaignSplitOptions) HasOptimizeFor() bool`

HasOptimizeFor returns a boolean if a field has been set.

### GetOptimizePeriodMinutes

`func (o *CampaignSplitOptions) GetOptimizePeriodMinutes() int32`

GetOptimizePeriodMinutes returns the OptimizePeriodMinutes field if non-nil, zero value otherwise.

### GetOptimizePeriodMinutesOk

`func (o *CampaignSplitOptions) GetOptimizePeriodMinutesOk() (*int32, bool)`

GetOptimizePeriodMinutesOk returns a tuple with the OptimizePeriodMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimizePeriodMinutes

`func (o *CampaignSplitOptions) SetOptimizePeriodMinutes(v int32)`

SetOptimizePeriodMinutes sets OptimizePeriodMinutes field to given value.

### HasOptimizePeriodMinutes

`func (o *CampaignSplitOptions) HasOptimizePeriodMinutes() bool`

HasOptimizePeriodMinutes returns a boolean if a field has been set.

### SetOptimizePeriodMinutesNil

`func (o *CampaignSplitOptions) SetOptimizePeriodMinutesNil(b bool)`

 SetOptimizePeriodMinutesNil sets the value for OptimizePeriodMinutes to be an explicit nil

### UnsetOptimizePeriodMinutes
`func (o *CampaignSplitOptions) UnsetOptimizePeriodMinutes()`

UnsetOptimizePeriodMinutes ensures that no value is present for OptimizePeriodMinutes, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


