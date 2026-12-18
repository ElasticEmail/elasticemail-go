# DomainCertificate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**DomainCertificateStatus**](DomainCertificateStatus.md) |  | 
**ExpiresAt** | Pointer to **NullableTime** | When the certificate expires, if one is installed. | [optional] 
**Error** | Pointer to **string** | Why installing the certificate failed, when Status is Failed. | [optional] 

## Methods

### NewDomainCertificate

`func NewDomainCertificate(status DomainCertificateStatus, ) *DomainCertificate`

NewDomainCertificate instantiates a new DomainCertificate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainCertificateWithDefaults

`func NewDomainCertificateWithDefaults() *DomainCertificate`

NewDomainCertificateWithDefaults instantiates a new DomainCertificate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *DomainCertificate) GetStatus() DomainCertificateStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DomainCertificate) GetStatusOk() (*DomainCertificateStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DomainCertificate) SetStatus(v DomainCertificateStatus)`

SetStatus sets Status field to given value.


### GetExpiresAt

`func (o *DomainCertificate) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *DomainCertificate) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *DomainCertificate) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *DomainCertificate) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *DomainCertificate) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *DomainCertificate) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetError

`func (o *DomainCertificate) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *DomainCertificate) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *DomainCertificate) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *DomainCertificate) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


