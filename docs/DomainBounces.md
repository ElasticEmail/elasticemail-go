# DomainBounces

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsesVerp** | **bool** | Whether bounces are tracked with VERP addresses. | 
**CustomDomain** | Pointer to **string** | Custom domain bounces are returned to, if set. | [optional] 
**IsCustomDomainDefault** | **bool** | Whether the custom bounce domain is the account default. | 

## Methods

### NewDomainBounces

`func NewDomainBounces(usesVerp bool, isCustomDomainDefault bool, ) *DomainBounces`

NewDomainBounces instantiates a new DomainBounces object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainBouncesWithDefaults

`func NewDomainBouncesWithDefaults() *DomainBounces`

NewDomainBouncesWithDefaults instantiates a new DomainBounces object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsesVerp

`func (o *DomainBounces) GetUsesVerp() bool`

GetUsesVerp returns the UsesVerp field if non-nil, zero value otherwise.

### GetUsesVerpOk

`func (o *DomainBounces) GetUsesVerpOk() (*bool, bool)`

GetUsesVerpOk returns a tuple with the UsesVerp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsesVerp

`func (o *DomainBounces) SetUsesVerp(v bool)`

SetUsesVerp sets UsesVerp field to given value.


### GetCustomDomain

`func (o *DomainBounces) GetCustomDomain() string`

GetCustomDomain returns the CustomDomain field if non-nil, zero value otherwise.

### GetCustomDomainOk

`func (o *DomainBounces) GetCustomDomainOk() (*string, bool)`

GetCustomDomainOk returns a tuple with the CustomDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomDomain

`func (o *DomainBounces) SetCustomDomain(v string)`

SetCustomDomain sets CustomDomain field to given value.

### HasCustomDomain

`func (o *DomainBounces) HasCustomDomain() bool`

HasCustomDomain returns a boolean if a field has been set.

### GetIsCustomDomainDefault

`func (o *DomainBounces) GetIsCustomDomainDefault() bool`

GetIsCustomDomainDefault returns the IsCustomDomainDefault field if non-nil, zero value otherwise.

### GetIsCustomDomainDefaultOk

`func (o *DomainBounces) GetIsCustomDomainDefaultOk() (*bool, bool)`

GetIsCustomDomainDefaultOk returns a tuple with the IsCustomDomainDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCustomDomainDefault

`func (o *DomainBounces) SetIsCustomDomainDefault(v bool)`

SetIsCustomDomainDefault sets IsCustomDomainDefault field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


