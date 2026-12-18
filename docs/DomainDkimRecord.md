# DomainDkimRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Selector** | **string** | DKIM selector. | 
**HostName** | **string** | Fully qualified host name to create the TXT record under, e.g. api._domainkey.example.com. | 
**RecordValue** | **string** | Value of the TXT record. | 

## Methods

### NewDomainDkimRecord

`func NewDomainDkimRecord(selector string, hostName string, recordValue string, ) *DomainDkimRecord`

NewDomainDkimRecord instantiates a new DomainDkimRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDomainDkimRecordWithDefaults

`func NewDomainDkimRecordWithDefaults() *DomainDkimRecord`

NewDomainDkimRecordWithDefaults instantiates a new DomainDkimRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelector

`func (o *DomainDkimRecord) GetSelector() string`

GetSelector returns the Selector field if non-nil, zero value otherwise.

### GetSelectorOk

`func (o *DomainDkimRecord) GetSelectorOk() (*string, bool)`

GetSelectorOk returns a tuple with the Selector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelector

`func (o *DomainDkimRecord) SetSelector(v string)`

SetSelector sets Selector field to given value.


### GetHostName

`func (o *DomainDkimRecord) GetHostName() string`

GetHostName returns the HostName field if non-nil, zero value otherwise.

### GetHostNameOk

`func (o *DomainDkimRecord) GetHostNameOk() (*string, bool)`

GetHostNameOk returns a tuple with the HostName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostName

`func (o *DomainDkimRecord) SetHostName(v string)`

SetHostName sets HostName field to given value.


### GetRecordValue

`func (o *DomainDkimRecord) GetRecordValue() string`

GetRecordValue returns the RecordValue field if non-nil, zero value otherwise.

### GetRecordValueOk

`func (o *DomainDkimRecord) GetRecordValueOk() (*string, bool)`

GetRecordValueOk returns a tuple with the RecordValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordValue

`func (o *DomainDkimRecord) SetRecordValue(v string)`

SetRecordValue sets RecordValue field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


