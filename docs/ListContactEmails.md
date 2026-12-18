# ListContactEmails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emails** | **[]string** | Addresses of the contacts, at least one and at most 1,000. Addresses that differ only in letter case count as one. | 

## Methods

### NewListContactEmails

`func NewListContactEmails(emails []string, ) *ListContactEmails`

NewListContactEmails instantiates a new ListContactEmails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListContactEmailsWithDefaults

`func NewListContactEmailsWithDefaults() *ListContactEmails`

NewListContactEmailsWithDefaults instantiates a new ListContactEmails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmails

`func (o *ListContactEmails) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *ListContactEmails) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *ListContactEmails) SetEmails(v []string)`

SetEmails sets Emails field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


