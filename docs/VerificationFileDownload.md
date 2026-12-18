# VerificationFileDownload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier of the completed verification file. | 
**FileName** | **string** | Name suggested to a browser when saving the ZIP file. | 
**ContentType** | **string** | Media type of the downloaded file. | 
**DownloadUrl** | **string** | Direct URL of the ZIP file. | 

## Methods

### NewVerificationFileDownload

`func NewVerificationFileDownload(id string, fileName string, contentType string, downloadUrl string, ) *VerificationFileDownload`

NewVerificationFileDownload instantiates a new VerificationFileDownload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerificationFileDownloadWithDefaults

`func NewVerificationFileDownloadWithDefaults() *VerificationFileDownload`

NewVerificationFileDownloadWithDefaults instantiates a new VerificationFileDownload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VerificationFileDownload) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VerificationFileDownload) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VerificationFileDownload) SetId(v string)`

SetId sets Id field to given value.


### GetFileName

`func (o *VerificationFileDownload) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *VerificationFileDownload) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *VerificationFileDownload) SetFileName(v string)`

SetFileName sets FileName field to given value.


### GetContentType

`func (o *VerificationFileDownload) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *VerificationFileDownload) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *VerificationFileDownload) SetContentType(v string)`

SetContentType sets ContentType field to given value.


### GetDownloadUrl

`func (o *VerificationFileDownload) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *VerificationFileDownload) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *VerificationFileDownload) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


