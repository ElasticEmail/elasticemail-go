# CampaignRecipients

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ListNames** | Pointer to **[]string** | Names of account lists to include or exclude. | [optional] 
**SegmentNames** | Pointer to **[]string** | Names of account segments to include or exclude. All Contacts selects every contact. | [optional] 

## Methods

### NewCampaignRecipients

`func NewCampaignRecipients() *CampaignRecipients`

NewCampaignRecipients instantiates a new CampaignRecipients object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignRecipientsWithDefaults

`func NewCampaignRecipientsWithDefaults() *CampaignRecipients`

NewCampaignRecipientsWithDefaults instantiates a new CampaignRecipients object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetListNames

`func (o *CampaignRecipients) GetListNames() []string`

GetListNames returns the ListNames field if non-nil, zero value otherwise.

### GetListNamesOk

`func (o *CampaignRecipients) GetListNamesOk() (*[]string, bool)`

GetListNamesOk returns a tuple with the ListNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListNames

`func (o *CampaignRecipients) SetListNames(v []string)`

SetListNames sets ListNames field to given value.

### HasListNames

`func (o *CampaignRecipients) HasListNames() bool`

HasListNames returns a boolean if a field has been set.

### GetSegmentNames

`func (o *CampaignRecipients) GetSegmentNames() []string`

GetSegmentNames returns the SegmentNames field if non-nil, zero value otherwise.

### GetSegmentNamesOk

`func (o *CampaignRecipients) GetSegmentNamesOk() (*[]string, bool)`

GetSegmentNamesOk returns a tuple with the SegmentNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSegmentNames

`func (o *CampaignRecipients) SetSegmentNames(v []string)`

SetSegmentNames sets SegmentNames field to given value.

### HasSegmentNames

`func (o *CampaignRecipients) HasSegmentNames() bool`

HasSegmentNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


