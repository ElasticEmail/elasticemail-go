# AccountSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PublicAccountID** | Pointer to **string** | Public key for limited access to your Account such as contact/add so you can use it safely on public websites. | [optional] 
**Email** | Pointer to **string** | Proper email address. | [optional] 
**IsSubaccount** | Pointer to **bool** | True, if this Account is a Sub-Account. Otherwise, false | [optional] 
**IsCurrentAccount** | Pointer to **bool** |  | [optional] 

## Methods

### NewAccountSummary

`func NewAccountSummary() *AccountSummary`

NewAccountSummary instantiates a new AccountSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountSummaryWithDefaults

`func NewAccountSummaryWithDefaults() *AccountSummary`

NewAccountSummaryWithDefaults instantiates a new AccountSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPublicAccountID

`func (o *AccountSummary) GetPublicAccountID() string`

GetPublicAccountID returns the PublicAccountID field if non-nil, zero value otherwise.

### GetPublicAccountIDOk

`func (o *AccountSummary) GetPublicAccountIDOk() (*string, bool)`

GetPublicAccountIDOk returns a tuple with the PublicAccountID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicAccountID

`func (o *AccountSummary) SetPublicAccountID(v string)`

SetPublicAccountID sets PublicAccountID field to given value.

### HasPublicAccountID

`func (o *AccountSummary) HasPublicAccountID() bool`

HasPublicAccountID returns a boolean if a field has been set.

### GetEmail

`func (o *AccountSummary) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AccountSummary) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AccountSummary) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *AccountSummary) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetIsSubaccount

`func (o *AccountSummary) GetIsSubaccount() bool`

GetIsSubaccount returns the IsSubaccount field if non-nil, zero value otherwise.

### GetIsSubaccountOk

`func (o *AccountSummary) GetIsSubaccountOk() (*bool, bool)`

GetIsSubaccountOk returns a tuple with the IsSubaccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSubaccount

`func (o *AccountSummary) SetIsSubaccount(v bool)`

SetIsSubaccount sets IsSubaccount field to given value.

### HasIsSubaccount

`func (o *AccountSummary) HasIsSubaccount() bool`

HasIsSubaccount returns a boolean if a field has been set.

### GetIsCurrentAccount

`func (o *AccountSummary) GetIsCurrentAccount() bool`

GetIsCurrentAccount returns the IsCurrentAccount field if non-nil, zero value otherwise.

### GetIsCurrentAccountOk

`func (o *AccountSummary) GetIsCurrentAccountOk() (*bool, bool)`

GetIsCurrentAccountOk returns a tuple with the IsCurrentAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCurrentAccount

`func (o *AccountSummary) SetIsCurrentAccount(v bool)`

SetIsCurrentAccount sets IsCurrentAccount field to given value.

### HasIsCurrentAccount

`func (o *AccountSummary) HasIsCurrentAccount() bool`

HasIsCurrentAccount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


