# DomainRestriction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The domain that was checked. | 
**IsRestricted** | **bool** | Whether the domain is a free provider or otherwise not allowed as a sending domain. | 

## Methods

### NewDomainRestriction

`func NewDomainRestriction(name string, isRestricted bool, ) *DomainRestriction`

NewDomainRestriction instantiates a new DomainRestriction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainRestrictionWithDefaults

`func NewDomainRestrictionWithDefaults() *DomainRestriction`

NewDomainRestrictionWithDefaults instantiates a new DomainRestriction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DomainRestriction) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DomainRestriction) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DomainRestriction) SetName(v string)`

SetName sets Name field to given value.


### GetIsRestricted

`func (o *DomainRestriction) GetIsRestricted() bool`

GetIsRestricted returns the IsRestricted field if non-nil, zero value otherwise.

### GetIsRestrictedOk

`func (o *DomainRestriction) GetIsRestrictedOk() (*bool, bool)`

GetIsRestrictedOk returns a tuple with the IsRestricted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRestricted

`func (o *DomainRestriction) SetIsRestricted(v bool)`

SetIsRestricted sets IsRestricted field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


