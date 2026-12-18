# VerificationFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier used by the file operations. | 
**FileName** | **string** | Original file name. | 
**Source** | **string** | Extension of the uploaded file, without the dot. | 
**State** | [**VerificationFileState**](VerificationFileState.md) |  | 
**Upload** | Pointer to [**VerificationFileUpload**](VerificationFileUpload.md) |  | [optional] 
**DateAdded** | **time.Time** | UTC time at which the file was uploaded. | 

## Methods

### NewVerificationFile

`func NewVerificationFile(id string, fileName string, source string, state VerificationFileState, dateAdded time.Time, ) *VerificationFile`

NewVerificationFile instantiates a new VerificationFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerificationFileWithDefaults

`func NewVerificationFileWithDefaults() *VerificationFile`

NewVerificationFileWithDefaults instantiates a new VerificationFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VerificationFile) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VerificationFile) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VerificationFile) SetId(v string)`

SetId sets Id field to given value.


### GetFileName

`func (o *VerificationFile) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *VerificationFile) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *VerificationFile) SetFileName(v string)`

SetFileName sets FileName field to given value.


### GetSource

`func (o *VerificationFile) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *VerificationFile) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *VerificationFile) SetSource(v string)`

SetSource sets Source field to given value.


### GetState

`func (o *VerificationFile) GetState() VerificationFileState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *VerificationFile) GetStateOk() (*VerificationFileState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *VerificationFile) SetState(v VerificationFileState)`

SetState sets State field to given value.


### GetUpload

`func (o *VerificationFile) GetUpload() VerificationFileUpload`

GetUpload returns the Upload field if non-nil, zero value otherwise.

### GetUploadOk

`func (o *VerificationFile) GetUploadOk() (*VerificationFileUpload, bool)`

GetUploadOk returns a tuple with the Upload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpload

`func (o *VerificationFile) SetUpload(v VerificationFileUpload)`

SetUpload sets Upload field to given value.

### HasUpload

`func (o *VerificationFile) HasUpload() bool`

HasUpload returns a boolean if a field has been set.

### GetDateAdded

`func (o *VerificationFile) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *VerificationFile) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *VerificationFile) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


