# SuppressionImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**SuppressionType**](SuppressionType.md) |  | 
**FileName** | **string** | Name of the imported file. | 

## Methods

### NewSuppressionImport

`func NewSuppressionImport(type_ SuppressionType, fileName string, ) *SuppressionImport`

NewSuppressionImport instantiates a new SuppressionImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSuppressionImportWithDefaults

`func NewSuppressionImportWithDefaults() *SuppressionImport`

NewSuppressionImportWithDefaults instantiates a new SuppressionImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SuppressionImport) GetType() SuppressionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SuppressionImport) GetTypeOk() (*SuppressionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SuppressionImport) SetType(v SuppressionType)`

SetType sets Type field to given value.


### GetFileName

`func (o *SuppressionImport) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *SuppressionImport) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *SuppressionImport) SetFileName(v string)`

SetFileName sets FileName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


