# VerificationFileUpload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EmailCount** | **int32** | Number of unique email addresses in the file. | 
**DuplicateEmailCount** | **int32** | Number of duplicate address rows ignored by verification. | 

## Methods

### NewVerificationFileUpload

`func NewVerificationFileUpload(emailCount int32, duplicateEmailCount int32, ) *VerificationFileUpload`

NewVerificationFileUpload instantiates a new VerificationFileUpload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerificationFileUploadWithDefaults

`func NewVerificationFileUploadWithDefaults() *VerificationFileUpload`

NewVerificationFileUploadWithDefaults instantiates a new VerificationFileUpload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmailCount

`func (o *VerificationFileUpload) GetEmailCount() int32`

GetEmailCount returns the EmailCount field if non-nil, zero value otherwise.

### GetEmailCountOk

`func (o *VerificationFileUpload) GetEmailCountOk() (*int32, bool)`

GetEmailCountOk returns a tuple with the EmailCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailCount

`func (o *VerificationFileUpload) SetEmailCount(v int32)`

SetEmailCount sets EmailCount field to given value.


### GetDuplicateEmailCount

`func (o *VerificationFileUpload) GetDuplicateEmailCount() int32`

GetDuplicateEmailCount returns the DuplicateEmailCount field if non-nil, zero value otherwise.

### GetDuplicateEmailCountOk

`func (o *VerificationFileUpload) GetDuplicateEmailCountOk() (*int32, bool)`

GetDuplicateEmailCountOk returns a tuple with the DuplicateEmailCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplicateEmailCount

`func (o *VerificationFileUpload) SetDuplicateEmailCount(v int32)`

SetDuplicateEmailCount sets DuplicateEmailCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


