# EmailsToSuppress

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emails** | **[]string** | Email addresses to suppress. A request may contain at most 1,000. | 

## Methods

### NewEmailsToSuppress

`func NewEmailsToSuppress(emails []string, ) *EmailsToSuppress`

NewEmailsToSuppress instantiates a new EmailsToSuppress object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailsToSuppressWithDefaults

`func NewEmailsToSuppressWithDefaults() *EmailsToSuppress`

NewEmailsToSuppressWithDefaults instantiates a new EmailsToSuppress object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmails

`func (o *EmailsToSuppress) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *EmailsToSuppress) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *EmailsToSuppress) SetEmails(v []string)`

SetEmails sets Emails field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


