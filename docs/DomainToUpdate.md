# DomainToUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsesVerp** | Pointer to **NullableBool** | Whether bounces for this domain are returned to a VERP address rather than the sender. | [optional] 
**CustomBouncesDomain** | Pointer to **string** | Domain that bounces are addressed to, e.g. bounces.example.com. Null leaves it unset. | [optional] 
**IsCustomBouncesDomainDefault** | Pointer to **NullableBool** | Whether the custom bounces domain is used by default. | [optional] 
**CertificateStatus** | Pointer to [**DomainCertificateStatus**](DomainCertificateStatus.md) |  | [optional] 

## Methods

### NewDomainToUpdate

`func NewDomainToUpdate() *DomainToUpdate`

NewDomainToUpdate instantiates a new DomainToUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainToUpdateWithDefaults

`func NewDomainToUpdateWithDefaults() *DomainToUpdate`

NewDomainToUpdateWithDefaults instantiates a new DomainToUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsesVerp

`func (o *DomainToUpdate) GetUsesVerp() bool`

GetUsesVerp returns the UsesVerp field if non-nil, zero value otherwise.

### GetUsesVerpOk

`func (o *DomainToUpdate) GetUsesVerpOk() (*bool, bool)`

GetUsesVerpOk returns a tuple with the UsesVerp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsesVerp

`func (o *DomainToUpdate) SetUsesVerp(v bool)`

SetUsesVerp sets UsesVerp field to given value.

### HasUsesVerp

`func (o *DomainToUpdate) HasUsesVerp() bool`

HasUsesVerp returns a boolean if a field has been set.

### SetUsesVerpNil

`func (o *DomainToUpdate) SetUsesVerpNil(b bool)`

 SetUsesVerpNil sets the value for UsesVerp to be an explicit nil

### UnsetUsesVerp
`func (o *DomainToUpdate) UnsetUsesVerp()`

UnsetUsesVerp ensures that no value is present for UsesVerp, not even an explicit nil
### GetCustomBouncesDomain

`func (o *DomainToUpdate) GetCustomBouncesDomain() string`

GetCustomBouncesDomain returns the CustomBouncesDomain field if non-nil, zero value otherwise.

### GetCustomBouncesDomainOk

`func (o *DomainToUpdate) GetCustomBouncesDomainOk() (*string, bool)`

GetCustomBouncesDomainOk returns a tuple with the CustomBouncesDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomBouncesDomain

`func (o *DomainToUpdate) SetCustomBouncesDomain(v string)`

SetCustomBouncesDomain sets CustomBouncesDomain field to given value.

### HasCustomBouncesDomain

`func (o *DomainToUpdate) HasCustomBouncesDomain() bool`

HasCustomBouncesDomain returns a boolean if a field has been set.

### GetIsCustomBouncesDomainDefault

`func (o *DomainToUpdate) GetIsCustomBouncesDomainDefault() bool`

GetIsCustomBouncesDomainDefault returns the IsCustomBouncesDomainDefault field if non-nil, zero value otherwise.

### GetIsCustomBouncesDomainDefaultOk

`func (o *DomainToUpdate) GetIsCustomBouncesDomainDefaultOk() (*bool, bool)`

GetIsCustomBouncesDomainDefaultOk returns a tuple with the IsCustomBouncesDomainDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCustomBouncesDomainDefault

`func (o *DomainToUpdate) SetIsCustomBouncesDomainDefault(v bool)`

SetIsCustomBouncesDomainDefault sets IsCustomBouncesDomainDefault field to given value.

### HasIsCustomBouncesDomainDefault

`func (o *DomainToUpdate) HasIsCustomBouncesDomainDefault() bool`

HasIsCustomBouncesDomainDefault returns a boolean if a field has been set.

### SetIsCustomBouncesDomainDefaultNil

`func (o *DomainToUpdate) SetIsCustomBouncesDomainDefaultNil(b bool)`

 SetIsCustomBouncesDomainDefaultNil sets the value for IsCustomBouncesDomainDefault to be an explicit nil

### UnsetIsCustomBouncesDomainDefault
`func (o *DomainToUpdate) UnsetIsCustomBouncesDomainDefault()`

UnsetIsCustomBouncesDomainDefault ensures that no value is present for IsCustomBouncesDomainDefault, not even an explicit nil
### GetCertificateStatus

`func (o *DomainToUpdate) GetCertificateStatus() DomainCertificateStatus`

GetCertificateStatus returns the CertificateStatus field if non-nil, zero value otherwise.

### GetCertificateStatusOk

`func (o *DomainToUpdate) GetCertificateStatusOk() (*DomainCertificateStatus, bool)`

GetCertificateStatusOk returns a tuple with the CertificateStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificateStatus

`func (o *DomainToUpdate) SetCertificateStatus(v DomainCertificateStatus)`

SetCertificateStatus sets CertificateStatus field to given value.

### HasCertificateStatus

`func (o *DomainToUpdate) HasCertificateStatus() bool`

HasCertificateStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


