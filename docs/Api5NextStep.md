# Api5NextStep

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Actor** | [**Api5Actor**](Api5Actor.md) |  | 
**Title** | **string** |  | 
**Operation** | Pointer to [**Api5Operation**](Api5Operation.md) |  | [optional] 
**DnsRecord** | Pointer to [**Api5DnsRecord**](Api5DnsRecord.md) |  | [optional] 
**RequestBody** | Pointer to [**Api5RequestBody**](Api5RequestBody.md) |  | [optional] 
**Clears** | **[]string** |  | 
**DocumentationUrl** | Pointer to **string** |  | [optional] 

## Methods

### NewApi5NextStep

`func NewApi5NextStep(id string, actor Api5Actor, title string, clears []string, ) *Api5NextStep`

NewApi5NextStep instantiates a new Api5NextStep object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApi5NextStepWithDefaults

`func NewApi5NextStepWithDefaults() *Api5NextStep`

NewApi5NextStepWithDefaults instantiates a new Api5NextStep object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Api5NextStep) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Api5NextStep) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Api5NextStep) SetId(v string)`

SetId sets Id field to given value.


### GetActor

`func (o *Api5NextStep) GetActor() Api5Actor`

GetActor returns the Actor field if non-nil, zero value otherwise.

### GetActorOk

`func (o *Api5NextStep) GetActorOk() (*Api5Actor, bool)`

GetActorOk returns a tuple with the Actor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActor

`func (o *Api5NextStep) SetActor(v Api5Actor)`

SetActor sets Actor field to given value.


### GetTitle

`func (o *Api5NextStep) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Api5NextStep) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Api5NextStep) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetOperation

`func (o *Api5NextStep) GetOperation() Api5Operation`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *Api5NextStep) GetOperationOk() (*Api5Operation, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *Api5NextStep) SetOperation(v Api5Operation)`

SetOperation sets Operation field to given value.

### HasOperation

`func (o *Api5NextStep) HasOperation() bool`

HasOperation returns a boolean if a field has been set.

### GetDnsRecord

`func (o *Api5NextStep) GetDnsRecord() Api5DnsRecord`

GetDnsRecord returns the DnsRecord field if non-nil, zero value otherwise.

### GetDnsRecordOk

`func (o *Api5NextStep) GetDnsRecordOk() (*Api5DnsRecord, bool)`

GetDnsRecordOk returns a tuple with the DnsRecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsRecord

`func (o *Api5NextStep) SetDnsRecord(v Api5DnsRecord)`

SetDnsRecord sets DnsRecord field to given value.

### HasDnsRecord

`func (o *Api5NextStep) HasDnsRecord() bool`

HasDnsRecord returns a boolean if a field has been set.

### GetRequestBody

`func (o *Api5NextStep) GetRequestBody() Api5RequestBody`

GetRequestBody returns the RequestBody field if non-nil, zero value otherwise.

### GetRequestBodyOk

`func (o *Api5NextStep) GetRequestBodyOk() (*Api5RequestBody, bool)`

GetRequestBodyOk returns a tuple with the RequestBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestBody

`func (o *Api5NextStep) SetRequestBody(v Api5RequestBody)`

SetRequestBody sets RequestBody field to given value.

### HasRequestBody

`func (o *Api5NextStep) HasRequestBody() bool`

HasRequestBody returns a boolean if a field has been set.

### GetClears

`func (o *Api5NextStep) GetClears() []string`

GetClears returns the Clears field if non-nil, zero value otherwise.

### GetClearsOk

`func (o *Api5NextStep) GetClearsOk() (*[]string, bool)`

GetClearsOk returns a tuple with the Clears field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClears

`func (o *Api5NextStep) SetClears(v []string)`

SetClears sets Clears field to given value.


### GetDocumentationUrl

`func (o *Api5NextStep) GetDocumentationUrl() string`

GetDocumentationUrl returns the DocumentationUrl field if non-nil, zero value otherwise.

### GetDocumentationUrlOk

`func (o *Api5NextStep) GetDocumentationUrlOk() (*string, bool)`

GetDocumentationUrlOk returns a tuple with the DocumentationUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocumentationUrl

`func (o *Api5NextStep) SetDocumentationUrl(v string)`

SetDocumentationUrl sets DocumentationUrl field to given value.

### HasDocumentationUrl

`func (o *Api5NextStep) HasDocumentationUrl() bool`

HasDocumentationUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


