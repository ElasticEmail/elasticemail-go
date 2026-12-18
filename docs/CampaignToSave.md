# CampaignToSave

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Campaign name. It is required when creating; on an update it must be omitted or equal the path name, because v5 does not rename campaigns. | [optional] 
**Status** | [**CampaignStatus**](CampaignStatus.md) |  | 
**Recipients** | [**CampaignRecipients**](CampaignRecipients.md) |  | 
**ExcludedRecipients** | Pointer to [**CampaignRecipients**](CampaignRecipients.md) |  | [optional] 
**Options** | Pointer to [**CampaignOptions**](CampaignOptions.md) |  | [optional] 
**Content** | [**[]CampaignContent**](CampaignContent.md) | Email content variants. At least one item is required. | 

## Methods

### NewCampaignToSave

`func NewCampaignToSave(status CampaignStatus, recipients CampaignRecipients, content []CampaignContent, ) *CampaignToSave`

NewCampaignToSave instantiates a new CampaignToSave object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignToSaveWithDefaults

`func NewCampaignToSaveWithDefaults() *CampaignToSave`

NewCampaignToSaveWithDefaults instantiates a new CampaignToSave object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CampaignToSave) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CampaignToSave) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CampaignToSave) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CampaignToSave) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStatus

`func (o *CampaignToSave) GetStatus() CampaignStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CampaignToSave) GetStatusOk() (*CampaignStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CampaignToSave) SetStatus(v CampaignStatus)`

SetStatus sets Status field to given value.


### GetRecipients

`func (o *CampaignToSave) GetRecipients() CampaignRecipients`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *CampaignToSave) GetRecipientsOk() (*CampaignRecipients, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *CampaignToSave) SetRecipients(v CampaignRecipients)`

SetRecipients sets Recipients field to given value.


### GetExcludedRecipients

`func (o *CampaignToSave) GetExcludedRecipients() CampaignRecipients`

GetExcludedRecipients returns the ExcludedRecipients field if non-nil, zero value otherwise.

### GetExcludedRecipientsOk

`func (o *CampaignToSave) GetExcludedRecipientsOk() (*CampaignRecipients, bool)`

GetExcludedRecipientsOk returns a tuple with the ExcludedRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludedRecipients

`func (o *CampaignToSave) SetExcludedRecipients(v CampaignRecipients)`

SetExcludedRecipients sets ExcludedRecipients field to given value.

### HasExcludedRecipients

`func (o *CampaignToSave) HasExcludedRecipients() bool`

HasExcludedRecipients returns a boolean if a field has been set.

### GetOptions

`func (o *CampaignToSave) GetOptions() CampaignOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CampaignToSave) GetOptionsOk() (*CampaignOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CampaignToSave) SetOptions(v CampaignOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CampaignToSave) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetContent

`func (o *CampaignToSave) GetContent() []CampaignContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *CampaignToSave) GetContentOk() (*[]CampaignContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *CampaignToSave) SetContent(v []CampaignContent)`

SetContent sets Content field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


