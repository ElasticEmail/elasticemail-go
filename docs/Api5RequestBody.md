# Api5RequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContentType** | **string** |  | 
**Parts** | [**[]Api5RequestPart**](Api5RequestPart.md) |  | 

## Methods

### NewApi5RequestBody

`func NewApi5RequestBody(contentType string, parts []Api5RequestPart, ) *Api5RequestBody`

NewApi5RequestBody instantiates a new Api5RequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApi5RequestBodyWithDefaults

`func NewApi5RequestBodyWithDefaults() *Api5RequestBody`

NewApi5RequestBodyWithDefaults instantiates a new Api5RequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContentType

`func (o *Api5RequestBody) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *Api5RequestBody) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *Api5RequestBody) SetContentType(v string)`

SetContentType sets ContentType field to given value.


### GetParts

`func (o *Api5RequestBody) GetParts() []Api5RequestPart`

GetParts returns the Parts field if non-nil, zero value otherwise.

### GetPartsOk

`func (o *Api5RequestBody) GetPartsOk() (*[]Api5RequestPart, bool)`

GetPartsOk returns a tuple with the Parts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParts

`func (o *Api5RequestBody) SetParts(v []Api5RequestPart)`

SetParts sets Parts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


