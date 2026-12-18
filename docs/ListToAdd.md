# ListToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name for the list, at most 128 characters, without an apostrophe, slash, backslash, newline or tab. It must not be the name of another list or segment on the account, nor &#39;All Contacts&#39;, the built-in segment of every contact. | 
**AllowUnsubscribe** | Pointer to **NullableBool** | Whether the unsubscribe page lets a recipient leave only this list, rather than unsubscribe from all email. Left out, it does not. | [optional] 
**Emails** | Pointer to **[]string** | Addresses of existing contacts to put on the list, at most 1,000. Left out or empty creates an empty list. | [optional] 

## Methods

### NewListToAdd

`func NewListToAdd(name string, ) *ListToAdd`

NewListToAdd instantiates a new ListToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListToAddWithDefaults

`func NewListToAddWithDefaults() *ListToAdd`

NewListToAddWithDefaults instantiates a new ListToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ListToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetAllowUnsubscribe

`func (o *ListToAdd) GetAllowUnsubscribe() bool`

GetAllowUnsubscribe returns the AllowUnsubscribe field if non-nil, zero value otherwise.

### GetAllowUnsubscribeOk

`func (o *ListToAdd) GetAllowUnsubscribeOk() (*bool, bool)`

GetAllowUnsubscribeOk returns a tuple with the AllowUnsubscribe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsubscribe

`func (o *ListToAdd) SetAllowUnsubscribe(v bool)`

SetAllowUnsubscribe sets AllowUnsubscribe field to given value.

### HasAllowUnsubscribe

`func (o *ListToAdd) HasAllowUnsubscribe() bool`

HasAllowUnsubscribe returns a boolean if a field has been set.

### SetAllowUnsubscribeNil

`func (o *ListToAdd) SetAllowUnsubscribeNil(b bool)`

 SetAllowUnsubscribeNil sets the value for AllowUnsubscribe to be an explicit nil

### UnsetAllowUnsubscribe
`func (o *ListToAdd) UnsetAllowUnsubscribe()`

UnsetAllowUnsubscribe ensures that no value is present for AllowUnsubscribe, not even an explicit nil
### GetEmails

`func (o *ListToAdd) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *ListToAdd) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *ListToAdd) SetEmails(v []string)`

SetEmails sets Emails field to given value.

### HasEmails

`func (o *ListToAdd) HasEmails() bool`

HasEmails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


