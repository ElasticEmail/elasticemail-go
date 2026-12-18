# ContactImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileName** | Pointer to **string** | The name of the file imported, for a file sent with the request. | [optional] 
**FileUrl** | Pointer to **string** | The URL the file is downloaded from, for an import from a URL. | [optional] 
**ListName** | Pointer to **string** | The list the contacts are added to, when one was given. | [optional] 

## Methods

### NewContactImport

`func NewContactImport() *ContactImport`

NewContactImport instantiates a new ContactImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactImportWithDefaults

`func NewContactImportWithDefaults() *ContactImport`

NewContactImportWithDefaults instantiates a new ContactImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileName

`func (o *ContactImport) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *ContactImport) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *ContactImport) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *ContactImport) HasFileName() bool`

HasFileName returns a boolean if a field has been set.

### GetFileUrl

`func (o *ContactImport) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *ContactImport) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *ContactImport) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.

### HasFileUrl

`func (o *ContactImport) HasFileUrl() bool`

HasFileUrl returns a boolean if a field has been set.

### GetListName

`func (o *ContactImport) GetListName() string`

GetListName returns the ListName field if non-nil, zero value otherwise.

### GetListNameOk

`func (o *ContactImport) GetListNameOk() (*string, bool)`

GetListNameOk returns a tuple with the ListName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListName

`func (o *ContactImport) SetListName(v string)`

SetListName sets ListName field to given value.

### HasListName

`func (o *ContactImport) HasListName() bool`

HasListName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


