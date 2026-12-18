# MergeFileEmail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MergeFileName** | **string** | File name of the &#39;files&#39; part that holds the recipients: a CSV with a header row, the email address in the first column, and one column per merge field used in the content as {name}. Every other file is attached. | 
**Content** | [**EmailContent**](EmailContent.md) |  | 
**Options** | Pointer to [**EmailOptions**](EmailOptions.md) |  | [optional] 

## Methods

### NewMergeFileEmail

`func NewMergeFileEmail(mergeFileName string, content EmailContent, ) *MergeFileEmail`

NewMergeFileEmail instantiates a new MergeFileEmail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMergeFileEmailWithDefaults

`func NewMergeFileEmailWithDefaults() *MergeFileEmail`

NewMergeFileEmailWithDefaults instantiates a new MergeFileEmail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMergeFileName

`func (o *MergeFileEmail) GetMergeFileName() string`

GetMergeFileName returns the MergeFileName field if non-nil, zero value otherwise.

### GetMergeFileNameOk

`func (o *MergeFileEmail) GetMergeFileNameOk() (*string, bool)`

GetMergeFileNameOk returns a tuple with the MergeFileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMergeFileName

`func (o *MergeFileEmail) SetMergeFileName(v string)`

SetMergeFileName sets MergeFileName field to given value.


### GetContent

`func (o *MergeFileEmail) GetContent() EmailContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *MergeFileEmail) GetContentOk() (*EmailContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *MergeFileEmail) SetContent(v EmailContent)`

SetContent sets Content field to given value.


### GetOptions

`func (o *MergeFileEmail) GetOptions() EmailOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *MergeFileEmail) GetOptionsOk() (*EmailOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *MergeFileEmail) SetOptions(v EmailOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *MergeFileEmail) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


