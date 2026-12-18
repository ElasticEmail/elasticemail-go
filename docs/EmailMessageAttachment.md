# EmailMessageAttachment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileName** | **string** | The file&#39;s name. | 
**ContentType** | Pointer to **string** | The file&#39;s content type, when known. | [optional] 
**Size** | Pointer to **NullableInt32** | The file&#39;s size in bytes, when known. | [optional] 

## Methods

### NewEmailMessageAttachment

`func NewEmailMessageAttachment(fileName string, ) *EmailMessageAttachment`

NewEmailMessageAttachment instantiates a new EmailMessageAttachment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailMessageAttachmentWithDefaults

`func NewEmailMessageAttachmentWithDefaults() *EmailMessageAttachment`

NewEmailMessageAttachmentWithDefaults instantiates a new EmailMessageAttachment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileName

`func (o *EmailMessageAttachment) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *EmailMessageAttachment) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *EmailMessageAttachment) SetFileName(v string)`

SetFileName sets FileName field to given value.


### GetContentType

`func (o *EmailMessageAttachment) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *EmailMessageAttachment) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *EmailMessageAttachment) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *EmailMessageAttachment) HasContentType() bool`

HasContentType returns a boolean if a field has been set.

### GetSize

`func (o *EmailMessageAttachment) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *EmailMessageAttachment) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *EmailMessageAttachment) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *EmailMessageAttachment) HasSize() bool`

HasSize returns a boolean if a field has been set.

### SetSizeNil

`func (o *EmailMessageAttachment) SetSizeNil(b bool)`

 SetSizeNil sets the value for Size to be an explicit nil

### UnsetSize
`func (o *EmailMessageAttachment) UnsetSize()`

UnsetSize ensures that no value is present for Size, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


