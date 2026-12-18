# TemplateCategoryItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The template name. | 
**TemplateType** | [**TemplateType**](TemplateType.md) |  | 
**DateAdded** | **time.Time** | When the template was created. | 
**Subject** | Pointer to **string** | The subject, if any. | [optional] 
**TemplateScope** | [**ListedTemplateScope**](ListedTemplateScope.md) |  | 
**IsPublic** | **bool** | Whether this record belongs to the selected gallery rather than the account. | 

## Methods

### NewTemplateCategoryItem

`func NewTemplateCategoryItem(name string, templateType TemplateType, dateAdded time.Time, templateScope ListedTemplateScope, isPublic bool, ) *TemplateCategoryItem`

NewTemplateCategoryItem instantiates a new TemplateCategoryItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplateCategoryItemWithDefaults

`func NewTemplateCategoryItemWithDefaults() *TemplateCategoryItem`

NewTemplateCategoryItemWithDefaults instantiates a new TemplateCategoryItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *TemplateCategoryItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TemplateCategoryItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TemplateCategoryItem) SetName(v string)`

SetName sets Name field to given value.


### GetTemplateType

`func (o *TemplateCategoryItem) GetTemplateType() TemplateType`

GetTemplateType returns the TemplateType field if non-nil, zero value otherwise.

### GetTemplateTypeOk

`func (o *TemplateCategoryItem) GetTemplateTypeOk() (*TemplateType, bool)`

GetTemplateTypeOk returns a tuple with the TemplateType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateType

`func (o *TemplateCategoryItem) SetTemplateType(v TemplateType)`

SetTemplateType sets TemplateType field to given value.


### GetDateAdded

`func (o *TemplateCategoryItem) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *TemplateCategoryItem) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *TemplateCategoryItem) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.


### GetSubject

`func (o *TemplateCategoryItem) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *TemplateCategoryItem) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *TemplateCategoryItem) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *TemplateCategoryItem) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetTemplateScope

`func (o *TemplateCategoryItem) GetTemplateScope() ListedTemplateScope`

GetTemplateScope returns the TemplateScope field if non-nil, zero value otherwise.

### GetTemplateScopeOk

`func (o *TemplateCategoryItem) GetTemplateScopeOk() (*ListedTemplateScope, bool)`

GetTemplateScopeOk returns a tuple with the TemplateScope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateScope

`func (o *TemplateCategoryItem) SetTemplateScope(v ListedTemplateScope)`

SetTemplateScope sets TemplateScope field to given value.


### GetIsPublic

`func (o *TemplateCategoryItem) GetIsPublic() bool`

GetIsPublic returns the IsPublic field if non-nil, zero value otherwise.

### GetIsPublicOk

`func (o *TemplateCategoryItem) GetIsPublicOk() (*bool, bool)`

GetIsPublicOk returns a tuple with the IsPublic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPublic

`func (o *TemplateCategoryItem) SetIsPublic(v bool)`

SetIsPublic sets IsPublic field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


