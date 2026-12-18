# NewSmtpCredential

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | **string** | The SMTP password, used with Name as the SMTP username. Returned only in this response and never again: store it now. If it is lost, delete the credential and create a new one. | 
**SmtpCredential** | [**SmtpCredentialDetails**](SmtpCredentialDetails.md) |  | 

## Methods

### NewNewSmtpCredential

`func NewNewSmtpCredential(password string, smtpCredential SmtpCredentialDetails, ) *NewSmtpCredential`

NewNewSmtpCredential instantiates a new NewSmtpCredential object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewSmtpCredentialWithDefaults

`func NewNewSmtpCredentialWithDefaults() *NewSmtpCredential`

NewNewSmtpCredentialWithDefaults instantiates a new NewSmtpCredential object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *NewSmtpCredential) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *NewSmtpCredential) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *NewSmtpCredential) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetSmtpCredential

`func (o *NewSmtpCredential) GetSmtpCredential() SmtpCredentialDetails`

GetSmtpCredential returns the SmtpCredential field if non-nil, zero value otherwise.

### GetSmtpCredentialOk

`func (o *NewSmtpCredential) GetSmtpCredentialOk() (*SmtpCredentialDetails, bool)`

GetSmtpCredentialOk returns a tuple with the SmtpCredential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpCredential

`func (o *NewSmtpCredential) SetSmtpCredential(v SmtpCredentialDetails)`

SetSmtpCredential sets SmtpCredential field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


