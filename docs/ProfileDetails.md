# ProfileDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TaxCode** | Pointer to **string** | Tax identifier. Can be null when it has not been provided. | [optional] 
**FirstName** | Pointer to **string** | First name. | [optional] 
**LastName** | Pointer to **string** | Last name. | [optional] 
**Company** | Pointer to **string** | Company name. | [optional] 
**Address1** | Pointer to **string** | First line of address. | [optional] 
**Address2** | Pointer to **string** | Second line of address. | [optional] 
**City** | Pointer to **string** | City. | [optional] 
**State** | Pointer to **string** | State or province. | [optional] 
**Zip** | Pointer to **string** | Zip/postal code. | [optional] 
**CountryID** | Pointer to **NullableInt32** | Numeric ID of country. A file with the list of countries is available &lt;a href&#x3D;\&quot;http://api.elasticemail.com/public/countries\&quot;&gt;&lt;b&gt;here&lt;/b&gt;&lt;/a&gt; | [optional] 
**Phone** | Pointer to **string** | Phone number. Can be null when it has not been provided. | [optional] 
**Email** | Pointer to **string** | Proper email address. | [optional] 
**AffiliateLink** | Pointer to **string** | URL for affiliating. | [optional] 

## Methods

### NewProfileDetails

`func NewProfileDetails() *ProfileDetails`

NewProfileDetails instantiates a new ProfileDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProfileDetailsWithDefaults

`func NewProfileDetailsWithDefaults() *ProfileDetails`

NewProfileDetailsWithDefaults instantiates a new ProfileDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTaxCode

`func (o *ProfileDetails) GetTaxCode() string`

GetTaxCode returns the TaxCode field if non-nil, zero value otherwise.

### GetTaxCodeOk

`func (o *ProfileDetails) GetTaxCodeOk() (*string, bool)`

GetTaxCodeOk returns a tuple with the TaxCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxCode

`func (o *ProfileDetails) SetTaxCode(v string)`

SetTaxCode sets TaxCode field to given value.

### HasTaxCode

`func (o *ProfileDetails) HasTaxCode() bool`

HasTaxCode returns a boolean if a field has been set.

### GetFirstName

`func (o *ProfileDetails) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *ProfileDetails) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *ProfileDetails) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *ProfileDetails) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *ProfileDetails) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *ProfileDetails) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *ProfileDetails) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *ProfileDetails) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetCompany

`func (o *ProfileDetails) GetCompany() string`

GetCompany returns the Company field if non-nil, zero value otherwise.

### GetCompanyOk

`func (o *ProfileDetails) GetCompanyOk() (*string, bool)`

GetCompanyOk returns a tuple with the Company field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompany

`func (o *ProfileDetails) SetCompany(v string)`

SetCompany sets Company field to given value.

### HasCompany

`func (o *ProfileDetails) HasCompany() bool`

HasCompany returns a boolean if a field has been set.

### GetAddress1

`func (o *ProfileDetails) GetAddress1() string`

GetAddress1 returns the Address1 field if non-nil, zero value otherwise.

### GetAddress1Ok

`func (o *ProfileDetails) GetAddress1Ok() (*string, bool)`

GetAddress1Ok returns a tuple with the Address1 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress1

`func (o *ProfileDetails) SetAddress1(v string)`

SetAddress1 sets Address1 field to given value.

### HasAddress1

`func (o *ProfileDetails) HasAddress1() bool`

HasAddress1 returns a boolean if a field has been set.

### GetAddress2

`func (o *ProfileDetails) GetAddress2() string`

GetAddress2 returns the Address2 field if non-nil, zero value otherwise.

### GetAddress2Ok

`func (o *ProfileDetails) GetAddress2Ok() (*string, bool)`

GetAddress2Ok returns a tuple with the Address2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress2

`func (o *ProfileDetails) SetAddress2(v string)`

SetAddress2 sets Address2 field to given value.

### HasAddress2

`func (o *ProfileDetails) HasAddress2() bool`

HasAddress2 returns a boolean if a field has been set.

### GetCity

`func (o *ProfileDetails) GetCity() string`

GetCity returns the City field if non-nil, zero value otherwise.

### GetCityOk

`func (o *ProfileDetails) GetCityOk() (*string, bool)`

GetCityOk returns a tuple with the City field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCity

`func (o *ProfileDetails) SetCity(v string)`

SetCity sets City field to given value.

### HasCity

`func (o *ProfileDetails) HasCity() bool`

HasCity returns a boolean if a field has been set.

### GetState

`func (o *ProfileDetails) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ProfileDetails) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ProfileDetails) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *ProfileDetails) HasState() bool`

HasState returns a boolean if a field has been set.

### GetZip

`func (o *ProfileDetails) GetZip() string`

GetZip returns the Zip field if non-nil, zero value otherwise.

### GetZipOk

`func (o *ProfileDetails) GetZipOk() (*string, bool)`

GetZipOk returns a tuple with the Zip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZip

`func (o *ProfileDetails) SetZip(v string)`

SetZip sets Zip field to given value.

### HasZip

`func (o *ProfileDetails) HasZip() bool`

HasZip returns a boolean if a field has been set.

### GetCountryID

`func (o *ProfileDetails) GetCountryID() int32`

GetCountryID returns the CountryID field if non-nil, zero value otherwise.

### GetCountryIDOk

`func (o *ProfileDetails) GetCountryIDOk() (*int32, bool)`

GetCountryIDOk returns a tuple with the CountryID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryID

`func (o *ProfileDetails) SetCountryID(v int32)`

SetCountryID sets CountryID field to given value.

### HasCountryID

`func (o *ProfileDetails) HasCountryID() bool`

HasCountryID returns a boolean if a field has been set.

### SetCountryIDNil

`func (o *ProfileDetails) SetCountryIDNil(b bool)`

 SetCountryIDNil sets the value for CountryID to be an explicit nil

### UnsetCountryID
`func (o *ProfileDetails) UnsetCountryID()`

UnsetCountryID ensures that no value is present for CountryID, not even an explicit nil
### GetPhone

`func (o *ProfileDetails) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *ProfileDetails) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *ProfileDetails) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *ProfileDetails) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetEmail

`func (o *ProfileDetails) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ProfileDetails) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ProfileDetails) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *ProfileDetails) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetAffiliateLink

`func (o *ProfileDetails) GetAffiliateLink() string`

GetAffiliateLink returns the AffiliateLink field if non-nil, zero value otherwise.

### GetAffiliateLinkOk

`func (o *ProfileDetails) GetAffiliateLinkOk() (*string, bool)`

GetAffiliateLinkOk returns a tuple with the AffiliateLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffiliateLink

`func (o *ProfileDetails) SetAffiliateLink(v string)`

SetAffiliateLink sets AffiliateLink field to given value.

### HasAffiliateLink

`func (o *ProfileDetails) HasAffiliateLink() bool`

HasAffiliateLink returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


