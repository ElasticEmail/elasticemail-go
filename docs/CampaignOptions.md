# CampaignOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeliveryOptimization** | Pointer to [**CampaignDeliveryOptimization**](CampaignDeliveryOptimization.md) |  | [optional] 
**TrackOpens** | Pointer to **NullableBool** | Whether open tracking is enabled. Null uses the account default. | [optional] 
**TrackClicks** | Pointer to **NullableBool** | Whether click tracking is enabled. Null uses the account default. | [optional] 
**ScheduleFor** | Pointer to **NullableTime** | UTC date and time to send this campaign, when scheduled. | [optional] 
**TriggerFrequency** | Pointer to **NullableFloat64** | Minutes between recurring sends. Defaults to 0 when omitted. | [optional] 
**TriggerCount** | Pointer to **NullableInt32** | Number of recurring sends. Defaults to 1 when omitted. | [optional] 
**SplitOptions** | Pointer to [**CampaignSplitOptions**](CampaignSplitOptions.md) |  | [optional] 
**SendAtLocalTime** | Pointer to **NullableBool** | Whether each recipient receives the email at its local time. | [optional] 

## Methods

### NewCampaignOptions

`func NewCampaignOptions() *CampaignOptions`

NewCampaignOptions instantiates a new CampaignOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignOptionsWithDefaults

`func NewCampaignOptionsWithDefaults() *CampaignOptions`

NewCampaignOptionsWithDefaults instantiates a new CampaignOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeliveryOptimization

`func (o *CampaignOptions) GetDeliveryOptimization() CampaignDeliveryOptimization`

GetDeliveryOptimization returns the DeliveryOptimization field if non-nil, zero value otherwise.

### GetDeliveryOptimizationOk

`func (o *CampaignOptions) GetDeliveryOptimizationOk() (*CampaignDeliveryOptimization, bool)`

GetDeliveryOptimizationOk returns a tuple with the DeliveryOptimization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryOptimization

`func (o *CampaignOptions) SetDeliveryOptimization(v CampaignDeliveryOptimization)`

SetDeliveryOptimization sets DeliveryOptimization field to given value.

### HasDeliveryOptimization

`func (o *CampaignOptions) HasDeliveryOptimization() bool`

HasDeliveryOptimization returns a boolean if a field has been set.

### GetTrackOpens

`func (o *CampaignOptions) GetTrackOpens() bool`

GetTrackOpens returns the TrackOpens field if non-nil, zero value otherwise.

### GetTrackOpensOk

`func (o *CampaignOptions) GetTrackOpensOk() (*bool, bool)`

GetTrackOpensOk returns a tuple with the TrackOpens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackOpens

`func (o *CampaignOptions) SetTrackOpens(v bool)`

SetTrackOpens sets TrackOpens field to given value.

### HasTrackOpens

`func (o *CampaignOptions) HasTrackOpens() bool`

HasTrackOpens returns a boolean if a field has been set.

### SetTrackOpensNil

`func (o *CampaignOptions) SetTrackOpensNil(b bool)`

 SetTrackOpensNil sets the value for TrackOpens to be an explicit nil

### UnsetTrackOpens
`func (o *CampaignOptions) UnsetTrackOpens()`

UnsetTrackOpens ensures that no value is present for TrackOpens, not even an explicit nil
### GetTrackClicks

`func (o *CampaignOptions) GetTrackClicks() bool`

GetTrackClicks returns the TrackClicks field if non-nil, zero value otherwise.

### GetTrackClicksOk

`func (o *CampaignOptions) GetTrackClicksOk() (*bool, bool)`

GetTrackClicksOk returns a tuple with the TrackClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackClicks

`func (o *CampaignOptions) SetTrackClicks(v bool)`

SetTrackClicks sets TrackClicks field to given value.

### HasTrackClicks

`func (o *CampaignOptions) HasTrackClicks() bool`

HasTrackClicks returns a boolean if a field has been set.

### SetTrackClicksNil

`func (o *CampaignOptions) SetTrackClicksNil(b bool)`

 SetTrackClicksNil sets the value for TrackClicks to be an explicit nil

### UnsetTrackClicks
`func (o *CampaignOptions) UnsetTrackClicks()`

UnsetTrackClicks ensures that no value is present for TrackClicks, not even an explicit nil
### GetScheduleFor

`func (o *CampaignOptions) GetScheduleFor() time.Time`

GetScheduleFor returns the ScheduleFor field if non-nil, zero value otherwise.

### GetScheduleForOk

`func (o *CampaignOptions) GetScheduleForOk() (*time.Time, bool)`

GetScheduleForOk returns a tuple with the ScheduleFor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleFor

`func (o *CampaignOptions) SetScheduleFor(v time.Time)`

SetScheduleFor sets ScheduleFor field to given value.

### HasScheduleFor

`func (o *CampaignOptions) HasScheduleFor() bool`

HasScheduleFor returns a boolean if a field has been set.

### SetScheduleForNil

`func (o *CampaignOptions) SetScheduleForNil(b bool)`

 SetScheduleForNil sets the value for ScheduleFor to be an explicit nil

### UnsetScheduleFor
`func (o *CampaignOptions) UnsetScheduleFor()`

UnsetScheduleFor ensures that no value is present for ScheduleFor, not even an explicit nil
### GetTriggerFrequency

`func (o *CampaignOptions) GetTriggerFrequency() float64`

GetTriggerFrequency returns the TriggerFrequency field if non-nil, zero value otherwise.

### GetTriggerFrequencyOk

`func (o *CampaignOptions) GetTriggerFrequencyOk() (*float64, bool)`

GetTriggerFrequencyOk returns a tuple with the TriggerFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerFrequency

`func (o *CampaignOptions) SetTriggerFrequency(v float64)`

SetTriggerFrequency sets TriggerFrequency field to given value.

### HasTriggerFrequency

`func (o *CampaignOptions) HasTriggerFrequency() bool`

HasTriggerFrequency returns a boolean if a field has been set.

### SetTriggerFrequencyNil

`func (o *CampaignOptions) SetTriggerFrequencyNil(b bool)`

 SetTriggerFrequencyNil sets the value for TriggerFrequency to be an explicit nil

### UnsetTriggerFrequency
`func (o *CampaignOptions) UnsetTriggerFrequency()`

UnsetTriggerFrequency ensures that no value is present for TriggerFrequency, not even an explicit nil
### GetTriggerCount

`func (o *CampaignOptions) GetTriggerCount() int32`

GetTriggerCount returns the TriggerCount field if non-nil, zero value otherwise.

### GetTriggerCountOk

`func (o *CampaignOptions) GetTriggerCountOk() (*int32, bool)`

GetTriggerCountOk returns a tuple with the TriggerCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerCount

`func (o *CampaignOptions) SetTriggerCount(v int32)`

SetTriggerCount sets TriggerCount field to given value.

### HasTriggerCount

`func (o *CampaignOptions) HasTriggerCount() bool`

HasTriggerCount returns a boolean if a field has been set.

### SetTriggerCountNil

`func (o *CampaignOptions) SetTriggerCountNil(b bool)`

 SetTriggerCountNil sets the value for TriggerCount to be an explicit nil

### UnsetTriggerCount
`func (o *CampaignOptions) UnsetTriggerCount()`

UnsetTriggerCount ensures that no value is present for TriggerCount, not even an explicit nil
### GetSplitOptions

`func (o *CampaignOptions) GetSplitOptions() CampaignSplitOptions`

GetSplitOptions returns the SplitOptions field if non-nil, zero value otherwise.

### GetSplitOptionsOk

`func (o *CampaignOptions) GetSplitOptionsOk() (*CampaignSplitOptions, bool)`

GetSplitOptionsOk returns a tuple with the SplitOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplitOptions

`func (o *CampaignOptions) SetSplitOptions(v CampaignSplitOptions)`

SetSplitOptions sets SplitOptions field to given value.

### HasSplitOptions

`func (o *CampaignOptions) HasSplitOptions() bool`

HasSplitOptions returns a boolean if a field has been set.

### GetSendAtLocalTime

`func (o *CampaignOptions) GetSendAtLocalTime() bool`

GetSendAtLocalTime returns the SendAtLocalTime field if non-nil, zero value otherwise.

### GetSendAtLocalTimeOk

`func (o *CampaignOptions) GetSendAtLocalTimeOk() (*bool, bool)`

GetSendAtLocalTimeOk returns a tuple with the SendAtLocalTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAtLocalTime

`func (o *CampaignOptions) SetSendAtLocalTime(v bool)`

SetSendAtLocalTime sets SendAtLocalTime field to given value.

### HasSendAtLocalTime

`func (o *CampaignOptions) HasSendAtLocalTime() bool`

HasSendAtLocalTime returns a boolean if a field has been set.

### SetSendAtLocalTimeNil

`func (o *CampaignOptions) SetSendAtLocalTimeNil(b bool)`

 SetSendAtLocalTimeNil sets the value for SendAtLocalTime to be an explicit nil

### UnsetSendAtLocalTime
`func (o *CampaignOptions) UnsetSendAtLocalTime()`

UnsetSendAtLocalTime ensures that no value is present for SendAtLocalTime, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


