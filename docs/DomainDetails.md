# DomainDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The domain name, e.g. example.com. | 
**IsDefault** | **bool** | Whether the account&#39;s default sender uses this domain. | 
**RequiresVerification** | **bool** | True while SPF, DKIM or the tracking domain still fail verification; emails from the domain may be delivered poorly until fixed. | 
**HasEverBeenVerified** | **bool** | Whether the domain passed verification at least once. | 
**Dns** | [**DomainDnsChecks**](DomainDnsChecks.md) |  | 
**DkimRecord** | Pointer to [**DomainDkimRecord**](DomainDkimRecord.md) |  | [optional] 
**Tracking** | [**DomainTracking**](DomainTracking.md) |  | 
**Bounces** | [**DomainBounces**](DomainBounces.md) |  | 
**IsMarkedForDeletion** | **bool** | Whether the domain&#39;s HTTPS tracking is scheduled for removal. | 

## Methods

### NewDomainDetails

`func NewDomainDetails(name string, isDefault bool, requiresVerification bool, hasEverBeenVerified bool, dns DomainDnsChecks, tracking DomainTracking, bounces DomainBounces, isMarkedForDeletion bool, ) *DomainDetails`

NewDomainDetails instantiates a new DomainDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainDetailsWithDefaults

`func NewDomainDetailsWithDefaults() *DomainDetails`

NewDomainDetailsWithDefaults instantiates a new DomainDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DomainDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DomainDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DomainDetails) SetName(v string)`

SetName sets Name field to given value.


### GetIsDefault

`func (o *DomainDetails) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *DomainDetails) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *DomainDetails) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.


### GetRequiresVerification

`func (o *DomainDetails) GetRequiresVerification() bool`

GetRequiresVerification returns the RequiresVerification field if non-nil, zero value otherwise.

### GetRequiresVerificationOk

`func (o *DomainDetails) GetRequiresVerificationOk() (*bool, bool)`

GetRequiresVerificationOk returns a tuple with the RequiresVerification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresVerification

`func (o *DomainDetails) SetRequiresVerification(v bool)`

SetRequiresVerification sets RequiresVerification field to given value.


### GetHasEverBeenVerified

`func (o *DomainDetails) GetHasEverBeenVerified() bool`

GetHasEverBeenVerified returns the HasEverBeenVerified field if non-nil, zero value otherwise.

### GetHasEverBeenVerifiedOk

`func (o *DomainDetails) GetHasEverBeenVerifiedOk() (*bool, bool)`

GetHasEverBeenVerifiedOk returns a tuple with the HasEverBeenVerified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasEverBeenVerified

`func (o *DomainDetails) SetHasEverBeenVerified(v bool)`

SetHasEverBeenVerified sets HasEverBeenVerified field to given value.


### GetDns

`func (o *DomainDetails) GetDns() DomainDnsChecks`

GetDns returns the Dns field if non-nil, zero value otherwise.

### GetDnsOk

`func (o *DomainDetails) GetDnsOk() (*DomainDnsChecks, bool)`

GetDnsOk returns a tuple with the Dns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDns

`func (o *DomainDetails) SetDns(v DomainDnsChecks)`

SetDns sets Dns field to given value.


### GetDkimRecord

`func (o *DomainDetails) GetDkimRecord() DomainDkimRecord`

GetDkimRecord returns the DkimRecord field if non-nil, zero value otherwise.

### GetDkimRecordOk

`func (o *DomainDetails) GetDkimRecordOk() (*DomainDkimRecord, bool)`

GetDkimRecordOk returns a tuple with the DkimRecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDkimRecord

`func (o *DomainDetails) SetDkimRecord(v DomainDkimRecord)`

SetDkimRecord sets DkimRecord field to given value.

### HasDkimRecord

`func (o *DomainDetails) HasDkimRecord() bool`

HasDkimRecord returns a boolean if a field has been set.

### GetTracking

`func (o *DomainDetails) GetTracking() DomainTracking`

GetTracking returns the Tracking field if non-nil, zero value otherwise.

### GetTrackingOk

`func (o *DomainDetails) GetTrackingOk() (*DomainTracking, bool)`

GetTrackingOk returns a tuple with the Tracking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTracking

`func (o *DomainDetails) SetTracking(v DomainTracking)`

SetTracking sets Tracking field to given value.


### GetBounces

`func (o *DomainDetails) GetBounces() DomainBounces`

GetBounces returns the Bounces field if non-nil, zero value otherwise.

### GetBouncesOk

`func (o *DomainDetails) GetBouncesOk() (*DomainBounces, bool)`

GetBouncesOk returns a tuple with the Bounces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBounces

`func (o *DomainDetails) SetBounces(v DomainBounces)`

SetBounces sets Bounces field to given value.


### GetIsMarkedForDeletion

`func (o *DomainDetails) GetIsMarkedForDeletion() bool`

GetIsMarkedForDeletion returns the IsMarkedForDeletion field if non-nil, zero value otherwise.

### GetIsMarkedForDeletionOk

`func (o *DomainDetails) GetIsMarkedForDeletionOk() (*bool, bool)`

GetIsMarkedForDeletionOk returns a tuple with the IsMarkedForDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMarkedForDeletion

`func (o *DomainDetails) SetIsMarkedForDeletion(v bool)`

SetIsMarkedForDeletion sets IsMarkedForDeletion field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


