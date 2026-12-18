# EventExport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier used to retrieve the export status. | 
**DownloadUrl** | **string** | Direct URL to download the export after its status becomes Ready. | 

## Methods

### NewEventExport

`func NewEventExport(id string, downloadUrl string, ) *EventExport`

NewEventExport instantiates a new EventExport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventExportWithDefaults

`func NewEventExportWithDefaults() *EventExport`

NewEventExportWithDefaults instantiates a new EventExport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EventExport) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventExport) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventExport) SetId(v string)`

SetId sets Id field to given value.


### GetDownloadUrl

`func (o *EventExport) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *EventExport) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *EventExport) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


