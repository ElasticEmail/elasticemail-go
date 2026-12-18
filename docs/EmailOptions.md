# EmailOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DelayMinutes** | Pointer to **NullableInt32** | How many minutes to hold the email before sending it, at most 50400 (35 days). Leave it out to send now. | [optional] 
**PoolName** | Pointer to **string** | Name of the account&#39;s IP pool to send through. | [optional] 
**ChannelName** | Pointer to **string** | Name of the channel the send is reported under. | [optional] 
**Encoding** | Pointer to [**EmailEncoding**](EmailEncoding.md) |  | [optional] 
**TrackOpens** | Pointer to **NullableBool** | Whether opens are tracked. Leave it out for the account&#39;s setting; only some accounts may turn it off. | [optional] 
**TrackClicks** | Pointer to **NullableBool** | Whether clicks are tracked. Leave it out for the account&#39;s setting; only some accounts may turn it off. | [optional] 

## Methods

### NewEmailOptions

`func NewEmailOptions() *EmailOptions`

NewEmailOptions instantiates a new EmailOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailOptionsWithDefaults

`func NewEmailOptionsWithDefaults() *EmailOptions`

NewEmailOptionsWithDefaults instantiates a new EmailOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDelayMinutes

`func (o *EmailOptions) GetDelayMinutes() int32`

GetDelayMinutes returns the DelayMinutes field if non-nil, zero value otherwise.

### GetDelayMinutesOk

`func (o *EmailOptions) GetDelayMinutesOk() (*int32, bool)`

GetDelayMinutesOk returns a tuple with the DelayMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayMinutes

`func (o *EmailOptions) SetDelayMinutes(v int32)`

SetDelayMinutes sets DelayMinutes field to given value.

### HasDelayMinutes

`func (o *EmailOptions) HasDelayMinutes() bool`

HasDelayMinutes returns a boolean if a field has been set.

### SetDelayMinutesNil

`func (o *EmailOptions) SetDelayMinutesNil(b bool)`

 SetDelayMinutesNil sets the value for DelayMinutes to be an explicit nil

### UnsetDelayMinutes
`func (o *EmailOptions) UnsetDelayMinutes()`

UnsetDelayMinutes ensures that no value is present for DelayMinutes, not even an explicit nil
### GetPoolName

`func (o *EmailOptions) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *EmailOptions) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *EmailOptions) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.

### HasPoolName

`func (o *EmailOptions) HasPoolName() bool`

HasPoolName returns a boolean if a field has been set.

### GetChannelName

`func (o *EmailOptions) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *EmailOptions) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *EmailOptions) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.

### HasChannelName

`func (o *EmailOptions) HasChannelName() bool`

HasChannelName returns a boolean if a field has been set.

### GetEncoding

`func (o *EmailOptions) GetEncoding() EmailEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *EmailOptions) GetEncodingOk() (*EmailEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *EmailOptions) SetEncoding(v EmailEncoding)`

SetEncoding sets Encoding field to given value.

### HasEncoding

`func (o *EmailOptions) HasEncoding() bool`

HasEncoding returns a boolean if a field has been set.

### GetTrackOpens

`func (o *EmailOptions) GetTrackOpens() bool`

GetTrackOpens returns the TrackOpens field if non-nil, zero value otherwise.

### GetTrackOpensOk

`func (o *EmailOptions) GetTrackOpensOk() (*bool, bool)`

GetTrackOpensOk returns a tuple with the TrackOpens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackOpens

`func (o *EmailOptions) SetTrackOpens(v bool)`

SetTrackOpens sets TrackOpens field to given value.

### HasTrackOpens

`func (o *EmailOptions) HasTrackOpens() bool`

HasTrackOpens returns a boolean if a field has been set.

### SetTrackOpensNil

`func (o *EmailOptions) SetTrackOpensNil(b bool)`

 SetTrackOpensNil sets the value for TrackOpens to be an explicit nil

### UnsetTrackOpens
`func (o *EmailOptions) UnsetTrackOpens()`

UnsetTrackOpens ensures that no value is present for TrackOpens, not even an explicit nil
### GetTrackClicks

`func (o *EmailOptions) GetTrackClicks() bool`

GetTrackClicks returns the TrackClicks field if non-nil, zero value otherwise.

### GetTrackClicksOk

`func (o *EmailOptions) GetTrackClicksOk() (*bool, bool)`

GetTrackClicksOk returns a tuple with the TrackClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrackClicks

`func (o *EmailOptions) SetTrackClicks(v bool)`

SetTrackClicks sets TrackClicks field to given value.

### HasTrackClicks

`func (o *EmailOptions) HasTrackClicks() bool`

HasTrackClicks returns a boolean if a field has been set.

### SetTrackClicksNil

`func (o *EmailOptions) SetTrackClicksNil(b bool)`

 SetTrackClicksNil sets the value for TrackClicks to be an explicit nil

### UnsetTrackClicks
`func (o *EmailOptions) UnsetTrackClicks()`

UnsetTrackClicks ensures that no value is present for TrackClicks, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


