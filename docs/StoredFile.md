# StoredFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileName** | **string** | Name used to identify the file. | 
**Size** | Pointer to **NullableInt32** | File size in bytes, when known. | [optional] 
**DateAdded** | **time.Time** | When the file was added. | 
**ExpirationDate** | Pointer to **NullableTime** | When the file expires, or null when no expiry is set. | [optional] 
**ContentType** | Pointer to **string** | Media type of the stored file. | [optional] 

## Methods

### NewStoredFile

`func NewStoredFile(fileName string, dateAdded time.Time, ) *StoredFile`

NewStoredFile instantiates a new StoredFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStoredFileWithDefaults

`func NewStoredFileWithDefaults() *StoredFile`

NewStoredFileWithDefaults instantiates a new StoredFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileName

`func (o *StoredFile) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *StoredFile) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *StoredFile) SetFileName(v string)`

SetFileName sets FileName field to given value.


### GetSize

`func (o *StoredFile) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *StoredFile) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *StoredFile) SetSize(v int32)`

SetSize sets Size field to given value.

### HasSize

`func (o *StoredFile) HasSize() bool`

HasSize returns a boolean if a field has been set.

### SetSizeNil

`func (o *StoredFile) SetSizeNil(b bool)`

 SetSizeNil sets the value for Size to be an explicit nil

### UnsetSize
`func (o *StoredFile) UnsetSize()`

UnsetSize ensures that no value is present for Size, not even an explicit nil
### GetDateAdded

`func (o *StoredFile) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *StoredFile) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *StoredFile) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.


### GetExpirationDate

`func (o *StoredFile) GetExpirationDate() time.Time`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *StoredFile) GetExpirationDateOk() (*time.Time, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *StoredFile) SetExpirationDate(v time.Time)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *StoredFile) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### SetExpirationDateNil

`func (o *StoredFile) SetExpirationDateNil(b bool)`

 SetExpirationDateNil sets the value for ExpirationDate to be an explicit nil

### UnsetExpirationDate
`func (o *StoredFile) UnsetExpirationDate()`

UnsetExpirationDate ensures that no value is present for ExpirationDate, not even an explicit nil
### GetContentType

`func (o *StoredFile) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *StoredFile) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *StoredFile) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *StoredFile) HasContentType() bool`

HasContentType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


