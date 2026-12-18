# DomainTracking

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**DomainTrackingType**](DomainTrackingType.md) |  | 
**RequestedType** | Pointer to [**DomainTrackingType**](DomainTrackingType.md) |  | [optional] 
**IsDomainValid** | **bool** | Whether the tracking (rewrite) domain resolves correctly. | 
**Status** | [**DomainTrackingStatus**](DomainTrackingStatus.md) |  | 
**Certificate** | [**DomainCertificate**](DomainCertificate.md) |  | 

## Methods

### NewDomainTracking

`func NewDomainTracking(type_ DomainTrackingType, isDomainValid bool, status DomainTrackingStatus, certificate DomainCertificate, ) *DomainTracking`

NewDomainTracking instantiates a new DomainTracking object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainTrackingWithDefaults

`func NewDomainTrackingWithDefaults() *DomainTracking`

NewDomainTrackingWithDefaults instantiates a new DomainTracking object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *DomainTracking) GetType() DomainTrackingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DomainTracking) GetTypeOk() (*DomainTrackingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DomainTracking) SetType(v DomainTrackingType)`

SetType sets Type field to given value.


### GetRequestedType

`func (o *DomainTracking) GetRequestedType() DomainTrackingType`

GetRequestedType returns the RequestedType field if non-nil, zero value otherwise.

### GetRequestedTypeOk

`func (o *DomainTracking) GetRequestedTypeOk() (*DomainTrackingType, bool)`

GetRequestedTypeOk returns a tuple with the RequestedType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestedType

`func (o *DomainTracking) SetRequestedType(v DomainTrackingType)`

SetRequestedType sets RequestedType field to given value.

### HasRequestedType

`func (o *DomainTracking) HasRequestedType() bool`

HasRequestedType returns a boolean if a field has been set.

### GetIsDomainValid

`func (o *DomainTracking) GetIsDomainValid() bool`

GetIsDomainValid returns the IsDomainValid field if non-nil, zero value otherwise.

### GetIsDomainValidOk

`func (o *DomainTracking) GetIsDomainValidOk() (*bool, bool)`

GetIsDomainValidOk returns a tuple with the IsDomainValid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDomainValid

`func (o *DomainTracking) SetIsDomainValid(v bool)`

SetIsDomainValid sets IsDomainValid field to given value.


### GetStatus

`func (o *DomainTracking) GetStatus() DomainTrackingStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DomainTracking) GetStatusOk() (*DomainTrackingStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DomainTracking) SetStatus(v DomainTrackingStatus)`

SetStatus sets Status field to given value.


### GetCertificate

`func (o *DomainTracking) GetCertificate() DomainCertificate`

GetCertificate returns the Certificate field if non-nil, zero value otherwise.

### GetCertificateOk

`func (o *DomainTracking) GetCertificateOk() (*DomainCertificate, bool)`

GetCertificateOk returns a tuple with the Certificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCertificate

`func (o *DomainTracking) SetCertificate(v DomainCertificate)`

SetCertificate sets Certificate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


