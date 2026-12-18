# TemplateToSave

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Unique name for the template. It is required for create and update; an update may rename the template by supplying a different name. Renames preserve letter case exactly. | 
**Subject** | Pointer to **string** | The email subject, or null to clear it on an update. | [optional] 
**Body** | Pointer to [**[]TemplateBodyPart**](TemplateBodyPart.md) | The HTML, CSS, plain-text and AMP body parts, or null to clear the body on an update. Each ContentType may appear at most once. | [optional] 
**TemplateScope** | [**TemplateScope**](TemplateScope.md) |  | 

## Methods

### NewTemplateToSave

`func NewTemplateToSave(name string, templateScope TemplateScope, ) *TemplateToSave`

NewTemplateToSave instantiates a new TemplateToSave object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplateToSaveWithDefaults

`func NewTemplateToSaveWithDefaults() *TemplateToSave`

NewTemplateToSaveWithDefaults instantiates a new TemplateToSave object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *TemplateToSave) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TemplateToSave) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TemplateToSave) SetName(v string)`

SetName sets Name field to given value.


### GetSubject

`func (o *TemplateToSave) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *TemplateToSave) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *TemplateToSave) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *TemplateToSave) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetBody

`func (o *TemplateToSave) GetBody() []TemplateBodyPart`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *TemplateToSave) GetBodyOk() (*[]TemplateBodyPart, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *TemplateToSave) SetBody(v []TemplateBodyPart)`

SetBody sets Body field to given value.

### HasBody

`func (o *TemplateToSave) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetTemplateScope

`func (o *TemplateToSave) GetTemplateScope() TemplateScope`

GetTemplateScope returns the TemplateScope field if non-nil, zero value otherwise.

### GetTemplateScopeOk

`func (o *TemplateToSave) GetTemplateScopeOk() (*TemplateScope, bool)`

GetTemplateScopeOk returns a tuple with the TemplateScope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateScope

`func (o *TemplateToSave) SetTemplateScope(v TemplateScope)`

SetTemplateScope sets TemplateScope field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


