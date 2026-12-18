# EmailBodyPart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContentType** | [**EmailBodyType**](EmailBodyType.md) |  | 
**Content** | Pointer to **string** | The part&#39;s content. | [optional] 
**Charset** | Pointer to **string** | Character set of the content, e.g. utf-8. Leave it out for the default. | [optional] 

## Methods

### NewEmailBodyPart

`func NewEmailBodyPart(contentType EmailBodyType, ) *EmailBodyPart`

NewEmailBodyPart instantiates a new EmailBodyPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailBodyPartWithDefaults

`func NewEmailBodyPartWithDefaults() *EmailBodyPart`

NewEmailBodyPartWithDefaults instantiates a new EmailBodyPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContentType

`func (o *EmailBodyPart) GetContentType() EmailBodyType`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *EmailBodyPart) GetContentTypeOk() (*EmailBodyType, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *EmailBodyPart) SetContentType(v EmailBodyType)`

SetContentType sets ContentType field to given value.


### GetContent

`func (o *EmailBodyPart) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EmailBodyPart) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EmailBodyPart) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *EmailBodyPart) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetCharset

`func (o *EmailBodyPart) GetCharset() string`

GetCharset returns the Charset field if non-nil, zero value otherwise.

### GetCharsetOk

`func (o *EmailBodyPart) GetCharsetOk() (*string, bool)`

GetCharsetOk returns a tuple with the Charset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharset

`func (o *EmailBodyPart) SetCharset(v string)`

SetCharset sets Charset field to given value.

### HasCharset

`func (o *EmailBodyPart) HasCharset() bool`

HasCharset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


