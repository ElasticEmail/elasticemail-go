# CampaignContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PoolName** | Pointer to **string** | Account pool used to send this content, when one is selected. | [optional] 
**From** | **string** | Verified sender address, optionally with a display name. | 
**ReplyTo** | Pointer to **string** | Reply-to address, optionally with a display name. | [optional] 
**Subject** | Pointer to **string** | Email subject line. | [optional] 
**TemplateName** | Pointer to **string** | Existing template name to apply, when one is selected. | [optional] 
**AttachFiles** | Pointer to **[]string** | Previously uploaded files to include as attachments. | [optional] 
**Utm** | Pointer to [**CampaignUtm**](CampaignUtm.md) |  | [optional] 

## Methods

### NewCampaignContent

`func NewCampaignContent(from string, ) *CampaignContent`

NewCampaignContent instantiates a new CampaignContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCampaignContentWithDefaults

`func NewCampaignContentWithDefaults() *CampaignContent`

NewCampaignContentWithDefaults instantiates a new CampaignContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPoolName

`func (o *CampaignContent) GetPoolName() string`

GetPoolName returns the PoolName field if non-nil, zero value otherwise.

### GetPoolNameOk

`func (o *CampaignContent) GetPoolNameOk() (*string, bool)`

GetPoolNameOk returns a tuple with the PoolName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoolName

`func (o *CampaignContent) SetPoolName(v string)`

SetPoolName sets PoolName field to given value.

### HasPoolName

`func (o *CampaignContent) HasPoolName() bool`

HasPoolName returns a boolean if a field has been set.

### GetFrom

`func (o *CampaignContent) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *CampaignContent) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *CampaignContent) SetFrom(v string)`

SetFrom sets From field to given value.


### GetReplyTo

`func (o *CampaignContent) GetReplyTo() string`

GetReplyTo returns the ReplyTo field if non-nil, zero value otherwise.

### GetReplyToOk

`func (o *CampaignContent) GetReplyToOk() (*string, bool)`

GetReplyToOk returns a tuple with the ReplyTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplyTo

`func (o *CampaignContent) SetReplyTo(v string)`

SetReplyTo sets ReplyTo field to given value.

### HasReplyTo

`func (o *CampaignContent) HasReplyTo() bool`

HasReplyTo returns a boolean if a field has been set.

### GetSubject

`func (o *CampaignContent) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *CampaignContent) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *CampaignContent) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *CampaignContent) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetTemplateName

`func (o *CampaignContent) GetTemplateName() string`

GetTemplateName returns the TemplateName field if non-nil, zero value otherwise.

### GetTemplateNameOk

`func (o *CampaignContent) GetTemplateNameOk() (*string, bool)`

GetTemplateNameOk returns a tuple with the TemplateName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateName

`func (o *CampaignContent) SetTemplateName(v string)`

SetTemplateName sets TemplateName field to given value.

### HasTemplateName

`func (o *CampaignContent) HasTemplateName() bool`

HasTemplateName returns a boolean if a field has been set.

### GetAttachFiles

`func (o *CampaignContent) GetAttachFiles() []string`

GetAttachFiles returns the AttachFiles field if non-nil, zero value otherwise.

### GetAttachFilesOk

`func (o *CampaignContent) GetAttachFilesOk() (*[]string, bool)`

GetAttachFilesOk returns a tuple with the AttachFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachFiles

`func (o *CampaignContent) SetAttachFiles(v []string)`

SetAttachFiles sets AttachFiles field to given value.

### HasAttachFiles

`func (o *CampaignContent) HasAttachFiles() bool`

HasAttachFiles returns a boolean if a field has been set.

### GetUtm

`func (o *CampaignContent) GetUtm() CampaignUtm`

GetUtm returns the Utm field if non-nil, zero value otherwise.

### GetUtmOk

`func (o *CampaignContent) GetUtmOk() (*CampaignUtm, bool)`

GetUtmOk returns a tuple with the Utm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtm

`func (o *CampaignContent) SetUtm(v CampaignUtm)`

SetUtm sets Utm field to given value.

### HasUtm

`func (o *CampaignContent) HasUtm() bool`

HasUtm returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


