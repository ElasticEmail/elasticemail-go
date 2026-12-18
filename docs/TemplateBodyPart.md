# TemplateBodyPart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContentType** | [**TemplateBodyType**](TemplateBodyType.md) |  | 
**Content** | Pointer to **string** | The part&#39;s content. | [optional] 
**Charset** | Pointer to **string** | Character set of the content, e.g. utf-8, when applicable. | [optional] 

## Methods

### NewTemplateBodyPart

`func NewTemplateBodyPart(contentType TemplateBodyType, ) *TemplateBodyPart`

NewTemplateBodyPart instantiates a new TemplateBodyPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplateBodyPartWithDefaults

`func NewTemplateBodyPartWithDefaults() *TemplateBodyPart`

NewTemplateBodyPartWithDefaults instantiates a new TemplateBodyPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContentType

`func (o *TemplateBodyPart) GetContentType() TemplateBodyType`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *TemplateBodyPart) GetContentTypeOk() (*TemplateBodyType, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *TemplateBodyPart) SetContentType(v TemplateBodyType)`

SetContentType sets ContentType field to given value.


### GetContent

`func (o *TemplateBodyPart) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *TemplateBodyPart) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *TemplateBodyPart) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *TemplateBodyPart) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetCharset

`func (o *TemplateBodyPart) GetCharset() string`

GetCharset returns the Charset field if non-nil, zero value otherwise.

### GetCharsetOk

`func (o *TemplateBodyPart) GetCharsetOk() (*string, bool)`

GetCharsetOk returns a tuple with the Charset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharset

`func (o *TemplateBodyPart) SetCharset(v string)`

SetCharset sets Charset field to given value.

### HasCharset

`func (o *TemplateBodyPart) HasCharset() bool`

HasCharset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


