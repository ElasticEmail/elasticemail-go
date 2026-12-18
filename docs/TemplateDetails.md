# TemplateDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TemplateType** | [**TemplateType**](TemplateType.md) |  | 
**Name** | **string** | The unique template name on this account. | 
**DateAdded** | **time.Time** | When the template was created. | 
**Subject** | Pointer to **string** | The email subject, when one is set. | [optional] 
**Body** | Pointer to [**[]TemplateBodyPart**](TemplateBodyPart.md) | The HTML, CSS, plain-text and AMP body parts, when set. | [optional] 
**TemplateScope** | [**TemplateScope**](TemplateScope.md) |  | 

## Methods

### NewTemplateDetails

`func NewTemplateDetails(templateType TemplateType, name string, dateAdded time.Time, templateScope TemplateScope, ) *TemplateDetails`

NewTemplateDetails instantiates a new TemplateDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplateDetailsWithDefaults

`func NewTemplateDetailsWithDefaults() *TemplateDetails`

NewTemplateDetailsWithDefaults instantiates a new TemplateDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTemplateType

`func (o *TemplateDetails) GetTemplateType() TemplateType`

GetTemplateType returns the TemplateType field if non-nil, zero value otherwise.

### GetTemplateTypeOk

`func (o *TemplateDetails) GetTemplateTypeOk() (*TemplateType, bool)`

GetTemplateTypeOk returns a tuple with the TemplateType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateType

`func (o *TemplateDetails) SetTemplateType(v TemplateType)`

SetTemplateType sets TemplateType field to given value.


### GetName

`func (o *TemplateDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TemplateDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TemplateDetails) SetName(v string)`

SetName sets Name field to given value.


### GetDateAdded

`func (o *TemplateDetails) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *TemplateDetails) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *TemplateDetails) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.


### GetSubject

`func (o *TemplateDetails) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *TemplateDetails) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *TemplateDetails) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *TemplateDetails) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetBody

`func (o *TemplateDetails) GetBody() []TemplateBodyPart`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *TemplateDetails) GetBodyOk() (*[]TemplateBodyPart, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *TemplateDetails) SetBody(v []TemplateBodyPart)`

SetBody sets Body field to given value.

### HasBody

`func (o *TemplateDetails) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetTemplateScope

`func (o *TemplateDetails) GetTemplateScope() TemplateScope`

GetTemplateScope returns the TemplateScope field if non-nil, zero value otherwise.

### GetTemplateScopeOk

`func (o *TemplateDetails) GetTemplateScopeOk() (*TemplateScope, bool)`

GetTemplateScopeOk returns a tuple with the TemplateScope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateScope

`func (o *TemplateDetails) SetTemplateScope(v TemplateScope)`

SetTemplateScope sets TemplateScope field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


