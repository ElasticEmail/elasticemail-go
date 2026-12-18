# ContactImportFromUrl

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileUrl** | **string** | The http or https URL of a CSV file, or of a ZIP archive holding one. It must lead to a public internet address, not a private, loopback or other internal one. | 
**ListName** | Pointer to **string** | The exact name of an existing list to add the contacts to. Leave out to add them to no list. | [optional] 
**EncodingName** | Pointer to **string** | The file&#39;s text encoding, such as utf-8 or iso-8859-1; utf-8 when left out. | [optional] 

## Methods

### NewContactImportFromUrl

`func NewContactImportFromUrl(fileUrl string, ) *ContactImportFromUrl`

NewContactImportFromUrl instantiates a new ContactImportFromUrl object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactImportFromUrlWithDefaults

`func NewContactImportFromUrlWithDefaults() *ContactImportFromUrl`

NewContactImportFromUrlWithDefaults instantiates a new ContactImportFromUrl object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileUrl

`func (o *ContactImportFromUrl) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *ContactImportFromUrl) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *ContactImportFromUrl) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.


### GetListName

`func (o *ContactImportFromUrl) GetListName() string`

GetListName returns the ListName field if non-nil, zero value otherwise.

### GetListNameOk

`func (o *ContactImportFromUrl) GetListNameOk() (*string, bool)`

GetListNameOk returns a tuple with the ListName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListName

`func (o *ContactImportFromUrl) SetListName(v string)`

SetListName sets ListName field to given value.

### HasListName

`func (o *ContactImportFromUrl) HasListName() bool`

HasListName returns a boolean if a field has been set.

### GetEncodingName

`func (o *ContactImportFromUrl) GetEncodingName() string`

GetEncodingName returns the EncodingName field if non-nil, zero value otherwise.

### GetEncodingNameOk

`func (o *ContactImportFromUrl) GetEncodingNameOk() (*string, bool)`

GetEncodingNameOk returns a tuple with the EncodingName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncodingName

`func (o *ContactImportFromUrl) SetEncodingName(v string)`

SetEncodingName sets EncodingName field to given value.

### HasEncodingName

`func (o *ContactImportFromUrl) HasEncodingName() bool`

HasEncodingName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


