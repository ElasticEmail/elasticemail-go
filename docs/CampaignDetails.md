# CampaignDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The campaign&#39;s unique name. | 
**Status** | [**CampaignStatus**](CampaignStatus.md) |  | 
**Recipients** | [**CampaignRecipients**](CampaignRecipients.md) |  | 
**ExcludedRecipients** | Pointer to [**CampaignRecipients**](CampaignRecipients.md) |  | [optional] 
**Options** | [**CampaignOptions**](CampaignOptions.md) |  | 
**Content** | Pointer to [**[]CampaignContent**](CampaignContent.md) | Email content variants. Multiple variants create a split campaign. | [optional] 

## Methods

### NewCampaignDetails

`func NewCampaignDetails(name string, status CampaignStatus, recipients CampaignRecipients, options CampaignOptions, ) *CampaignDetails`

NewCampaignDetails instantiates a new CampaignDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignDetailsWithDefaults

`func NewCampaignDetailsWithDefaults() *CampaignDetails`

NewCampaignDetailsWithDefaults instantiates a new CampaignDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CampaignDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CampaignDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CampaignDetails) SetName(v string)`

SetName sets Name field to given value.


### GetStatus

`func (o *CampaignDetails) GetStatus() CampaignStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CampaignDetails) GetStatusOk() (*CampaignStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CampaignDetails) SetStatus(v CampaignStatus)`

SetStatus sets Status field to given value.


### GetRecipients

`func (o *CampaignDetails) GetRecipients() CampaignRecipients`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *CampaignDetails) GetRecipientsOk() (*CampaignRecipients, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *CampaignDetails) SetRecipients(v CampaignRecipients)`

SetRecipients sets Recipients field to given value.


### GetExcludedRecipients

`func (o *CampaignDetails) GetExcludedRecipients() CampaignRecipients`

GetExcludedRecipients returns the ExcludedRecipients field if non-nil, zero value otherwise.

### GetExcludedRecipientsOk

`func (o *CampaignDetails) GetExcludedRecipientsOk() (*CampaignRecipients, bool)`

GetExcludedRecipientsOk returns a tuple with the ExcludedRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludedRecipients

`func (o *CampaignDetails) SetExcludedRecipients(v CampaignRecipients)`

SetExcludedRecipients sets ExcludedRecipients field to given value.

### HasExcludedRecipients

`func (o *CampaignDetails) HasExcludedRecipients() bool`

HasExcludedRecipients returns a boolean if a field has been set.

### GetOptions

`func (o *CampaignDetails) GetOptions() CampaignOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CampaignDetails) GetOptionsOk() (*CampaignOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CampaignDetails) SetOptions(v CampaignOptions)`

SetOptions sets Options field to given value.


### GetContent

`func (o *CampaignDetails) GetContent() []CampaignContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *CampaignDetails) GetContentOk() (*[]CampaignContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *CampaignDetails) SetContent(v []CampaignContent)`

SetContent sets Content field to given value.

### HasContent

`func (o *CampaignDetails) HasContent() bool`

HasContent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


