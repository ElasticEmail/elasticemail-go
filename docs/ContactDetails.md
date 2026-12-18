# ContactDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The contact&#39;s email address. | 
**Status** | [**ContactStatus**](ContactStatus.md) |  | 
**MarketingBlockedReason** | Pointer to **string** | Why the contact&#39;s status stops marketing email, such as campaigns and automations; null when it does not. Only the status is considered here. When an email is sent, it can also be stopped by the account&#39;s block list, its plan, a remediation or the contact&#39;s score. | [optional] 
**TransactionalBlockedReason** | Pointer to **string** | Why the contact&#39;s status stops transactional email; null when it does not. Only the status is considered here, as for marketing email. | [optional] 
**FirstName** | Pointer to **string** | The contact&#39;s first name. | [optional] 
**LastName** | Pointer to **string** | The contact&#39;s last name. | [optional] 
**CustomFields** | Pointer to [**[]ContactCustomField**](ContactCustomField.md) | The contact&#39;s values for the account&#39;s custom contact fields. | [optional] 
**Consent** | Pointer to [**ContactConsent**](ContactConsent.md) |  | [optional] 
**Source** | [**ContactSource**](ContactSource.md) |  | 
**SourceInfo** | Pointer to **string** | More about where the contact was added from, when recorded. | [optional] 
**DateAdded** | Pointer to **NullableTime** | When the contact was added. | [optional] 
**DateUpdated** | Pointer to **NullableTime** | When the contact was last changed. | [optional] 
**StatusChangeDate** | Pointer to **NullableTime** | When the contact&#39;s status last changed. | [optional] 
**Activity** | Pointer to [**ContactActivity**](ContactActivity.md) |  | [optional] 

## Methods

### NewContactDetails

`func NewContactDetails(email string, status ContactStatus, source ContactSource, ) *ContactDetails`

NewContactDetails instantiates a new ContactDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactDetailsWithDefaults

`func NewContactDetailsWithDefaults() *ContactDetails`

NewContactDetailsWithDefaults instantiates a new ContactDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ContactDetails) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ContactDetails) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ContactDetails) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetStatus

`func (o *ContactDetails) GetStatus() ContactStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ContactDetails) GetStatusOk() (*ContactStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ContactDetails) SetStatus(v ContactStatus)`

SetStatus sets Status field to given value.


### GetMarketingBlockedReason

`func (o *ContactDetails) GetMarketingBlockedReason() string`

GetMarketingBlockedReason returns the MarketingBlockedReason field if non-nil, zero value otherwise.

### GetMarketingBlockedReasonOk

`func (o *ContactDetails) GetMarketingBlockedReasonOk() (*string, bool)`

GetMarketingBlockedReasonOk returns a tuple with the MarketingBlockedReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarketingBlockedReason

`func (o *ContactDetails) SetMarketingBlockedReason(v string)`

SetMarketingBlockedReason sets MarketingBlockedReason field to given value.

### HasMarketingBlockedReason

`func (o *ContactDetails) HasMarketingBlockedReason() bool`

HasMarketingBlockedReason returns a boolean if a field has been set.

### GetTransactionalBlockedReason

`func (o *ContactDetails) GetTransactionalBlockedReason() string`

GetTransactionalBlockedReason returns the TransactionalBlockedReason field if non-nil, zero value otherwise.

### GetTransactionalBlockedReasonOk

`func (o *ContactDetails) GetTransactionalBlockedReasonOk() (*string, bool)`

GetTransactionalBlockedReasonOk returns a tuple with the TransactionalBlockedReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionalBlockedReason

`func (o *ContactDetails) SetTransactionalBlockedReason(v string)`

SetTransactionalBlockedReason sets TransactionalBlockedReason field to given value.

### HasTransactionalBlockedReason

`func (o *ContactDetails) HasTransactionalBlockedReason() bool`

HasTransactionalBlockedReason returns a boolean if a field has been set.

### GetFirstName

`func (o *ContactDetails) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *ContactDetails) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *ContactDetails) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *ContactDetails) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *ContactDetails) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *ContactDetails) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *ContactDetails) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *ContactDetails) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetCustomFields

`func (o *ContactDetails) GetCustomFields() []ContactCustomField`

GetCustomFields returns the CustomFields field if non-nil, zero value otherwise.

### GetCustomFieldsOk

`func (o *ContactDetails) GetCustomFieldsOk() (*[]ContactCustomField, bool)`

GetCustomFieldsOk returns a tuple with the CustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomFields

`func (o *ContactDetails) SetCustomFields(v []ContactCustomField)`

SetCustomFields sets CustomFields field to given value.

### HasCustomFields

`func (o *ContactDetails) HasCustomFields() bool`

HasCustomFields returns a boolean if a field has been set.

### GetConsent

`func (o *ContactDetails) GetConsent() ContactConsent`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *ContactDetails) GetConsentOk() (*ContactConsent, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *ContactDetails) SetConsent(v ContactConsent)`

SetConsent sets Consent field to given value.

### HasConsent

`func (o *ContactDetails) HasConsent() bool`

HasConsent returns a boolean if a field has been set.

### GetSource

`func (o *ContactDetails) GetSource() ContactSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ContactDetails) GetSourceOk() (*ContactSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ContactDetails) SetSource(v ContactSource)`

SetSource sets Source field to given value.


### GetSourceInfo

`func (o *ContactDetails) GetSourceInfo() string`

GetSourceInfo returns the SourceInfo field if non-nil, zero value otherwise.

### GetSourceInfoOk

`func (o *ContactDetails) GetSourceInfoOk() (*string, bool)`

GetSourceInfoOk returns a tuple with the SourceInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceInfo

`func (o *ContactDetails) SetSourceInfo(v string)`

SetSourceInfo sets SourceInfo field to given value.

### HasSourceInfo

`func (o *ContactDetails) HasSourceInfo() bool`

HasSourceInfo returns a boolean if a field has been set.

### GetDateAdded

`func (o *ContactDetails) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *ContactDetails) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *ContactDetails) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.

### HasDateAdded

`func (o *ContactDetails) HasDateAdded() bool`

HasDateAdded returns a boolean if a field has been set.

### SetDateAddedNil

`func (o *ContactDetails) SetDateAddedNil(b bool)`

 SetDateAddedNil sets the value for DateAdded to be an explicit nil

### UnsetDateAdded
`func (o *ContactDetails) UnsetDateAdded()`

UnsetDateAdded ensures that no value is present for DateAdded, not even an explicit nil
### GetDateUpdated

`func (o *ContactDetails) GetDateUpdated() time.Time`

GetDateUpdated returns the DateUpdated field if non-nil, zero value otherwise.

### GetDateUpdatedOk

`func (o *ContactDetails) GetDateUpdatedOk() (*time.Time, bool)`

GetDateUpdatedOk returns a tuple with the DateUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateUpdated

`func (o *ContactDetails) SetDateUpdated(v time.Time)`

SetDateUpdated sets DateUpdated field to given value.

### HasDateUpdated

`func (o *ContactDetails) HasDateUpdated() bool`

HasDateUpdated returns a boolean if a field has been set.

### SetDateUpdatedNil

`func (o *ContactDetails) SetDateUpdatedNil(b bool)`

 SetDateUpdatedNil sets the value for DateUpdated to be an explicit nil

### UnsetDateUpdated
`func (o *ContactDetails) UnsetDateUpdated()`

UnsetDateUpdated ensures that no value is present for DateUpdated, not even an explicit nil
### GetStatusChangeDate

`func (o *ContactDetails) GetStatusChangeDate() time.Time`

GetStatusChangeDate returns the StatusChangeDate field if non-nil, zero value otherwise.

### GetStatusChangeDateOk

`func (o *ContactDetails) GetStatusChangeDateOk() (*time.Time, bool)`

GetStatusChangeDateOk returns a tuple with the StatusChangeDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusChangeDate

`func (o *ContactDetails) SetStatusChangeDate(v time.Time)`

SetStatusChangeDate sets StatusChangeDate field to given value.

### HasStatusChangeDate

`func (o *ContactDetails) HasStatusChangeDate() bool`

HasStatusChangeDate returns a boolean if a field has been set.

### SetStatusChangeDateNil

`func (o *ContactDetails) SetStatusChangeDateNil(b bool)`

 SetStatusChangeDateNil sets the value for StatusChangeDate to be an explicit nil

### UnsetStatusChangeDate
`func (o *ContactDetails) UnsetStatusChangeDate()`

UnsetStatusChangeDate ensures that no value is present for StatusChangeDate, not even an explicit nil
### GetActivity

`func (o *ContactDetails) GetActivity() ContactActivity`

GetActivity returns the Activity field if non-nil, zero value otherwise.

### GetActivityOk

`func (o *ContactDetails) GetActivityOk() (*ContactActivity, bool)`

GetActivityOk returns a tuple with the Activity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActivity

`func (o *ContactDetails) SetActivity(v ContactActivity)`

SetActivity sets Activity field to given value.

### HasActivity

`func (o *ContactDetails) HasActivity() bool`

HasActivity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


