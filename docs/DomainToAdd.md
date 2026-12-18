# DomainToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The domain name to send from, e.g. example.com. Without a protocol, port or path. | 
**SetAsDefault** | Pointer to **NullableBool** | Whether to make this domain the account&#39;s default sender. Applied once its SPF record verifies, not before. | [optional] 

## Methods

### NewDomainToAdd

`func NewDomainToAdd(name string, ) *DomainToAdd`

NewDomainToAdd instantiates a new DomainToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainToAddWithDefaults

`func NewDomainToAddWithDefaults() *DomainToAdd`

NewDomainToAddWithDefaults instantiates a new DomainToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DomainToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DomainToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DomainToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetSetAsDefault

`func (o *DomainToAdd) GetSetAsDefault() bool`

GetSetAsDefault returns the SetAsDefault field if non-nil, zero value otherwise.

### GetSetAsDefaultOk

`func (o *DomainToAdd) GetSetAsDefaultOk() (*bool, bool)`

GetSetAsDefaultOk returns a tuple with the SetAsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetAsDefault

`func (o *DomainToAdd) SetSetAsDefault(v bool)`

SetSetAsDefault sets SetAsDefault field to given value.

### HasSetAsDefault

`func (o *DomainToAdd) HasSetAsDefault() bool`

HasSetAsDefault returns a boolean if a field has been set.

### SetSetAsDefaultNil

`func (o *DomainToAdd) SetSetAsDefaultNil(b bool)`

 SetSetAsDefaultNil sets the value for SetAsDefault to be an explicit nil

### UnsetSetAsDefault
`func (o *DomainToAdd) UnsetSetAsDefault()`

UnsetSetAsDefault ensures that no value is present for SetAsDefault, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


