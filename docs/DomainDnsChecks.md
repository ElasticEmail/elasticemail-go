# DomainDnsChecks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Spf** | **bool** | Whether a valid SPF record including Elastic Email was found. | 
**Dkim** | **bool** | Whether a valid DKIM record was found. | 
**Mx** | **bool** | Whether the domain has a valid MX record. | 
**Dmarc** | **bool** | Whether a valid DMARC record was found. | 

## Methods

### NewDomainDnsChecks

`func NewDomainDnsChecks(spf bool, dkim bool, mx bool, dmarc bool, ) *DomainDnsChecks`

NewDomainDnsChecks instantiates a new DomainDnsChecks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainDnsChecksWithDefaults

`func NewDomainDnsChecksWithDefaults() *DomainDnsChecks`

NewDomainDnsChecksWithDefaults instantiates a new DomainDnsChecks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSpf

`func (o *DomainDnsChecks) GetSpf() bool`

GetSpf returns the Spf field if non-nil, zero value otherwise.

### GetSpfOk

`func (o *DomainDnsChecks) GetSpfOk() (*bool, bool)`

GetSpfOk returns a tuple with the Spf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpf

`func (o *DomainDnsChecks) SetSpf(v bool)`

SetSpf sets Spf field to given value.


### GetDkim

`func (o *DomainDnsChecks) GetDkim() bool`

GetDkim returns the Dkim field if non-nil, zero value otherwise.

### GetDkimOk

`func (o *DomainDnsChecks) GetDkimOk() (*bool, bool)`

GetDkimOk returns a tuple with the Dkim field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDkim

`func (o *DomainDnsChecks) SetDkim(v bool)`

SetDkim sets Dkim field to given value.


### GetMx

`func (o *DomainDnsChecks) GetMx() bool`

GetMx returns the Mx field if non-nil, zero value otherwise.

### GetMxOk

`func (o *DomainDnsChecks) GetMxOk() (*bool, bool)`

GetMxOk returns a tuple with the Mx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMx

`func (o *DomainDnsChecks) SetMx(v bool)`

SetMx sets Mx field to given value.


### GetDmarc

`func (o *DomainDnsChecks) GetDmarc() bool`

GetDmarc returns the Dmarc field if non-nil, zero value otherwise.

### GetDmarcOk

`func (o *DomainDnsChecks) GetDmarcOk() (*bool, bool)`

GetDmarcOk returns a tuple with the Dmarc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDmarc

`func (o *DomainDnsChecks) SetDmarc(v bool)`

SetDmarc sets Dmarc field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


