# Account

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identity** | Pointer to [**IdentityDetails**](IdentityDetails.md) |  | [optional] 
**Profile** | Pointer to [**ProfileDetails**](ProfileDetails.md) |  | [optional] 
**Branding** | Pointer to [**BrandingDetails**](BrandingDetails.md) |  | [optional] 
**Usage** | Pointer to [**UsageDetails**](UsageDetails.md) |  | [optional] 
**Billing** | Pointer to [**BillingDetails**](BillingDetails.md) |  | [optional] 
**Sending** | Pointer to [**SendingDetails**](SendingDetails.md) |  | [optional] 
**Features** | Pointer to [**FeatureDetails**](FeatureDetails.md) |  | [optional] 

## Methods

### NewAccount

`func NewAccount() *Account`

NewAccount instantiates a new Account object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountWithDefaults

`func NewAccountWithDefaults() *Account`

NewAccountWithDefaults instantiates a new Account object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentity

`func (o *Account) GetIdentity() IdentityDetails`

GetIdentity returns the Identity field if non-nil, zero value otherwise.

### GetIdentityOk

`func (o *Account) GetIdentityOk() (*IdentityDetails, bool)`

GetIdentityOk returns a tuple with the Identity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentity

`func (o *Account) SetIdentity(v IdentityDetails)`

SetIdentity sets Identity field to given value.

### HasIdentity

`func (o *Account) HasIdentity() bool`

HasIdentity returns a boolean if a field has been set.

### GetProfile

`func (o *Account) GetProfile() ProfileDetails`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *Account) GetProfileOk() (*ProfileDetails, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *Account) SetProfile(v ProfileDetails)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *Account) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetBranding

`func (o *Account) GetBranding() BrandingDetails`

GetBranding returns the Branding field if non-nil, zero value otherwise.

### GetBrandingOk

`func (o *Account) GetBrandingOk() (*BrandingDetails, bool)`

GetBrandingOk returns a tuple with the Branding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranding

`func (o *Account) SetBranding(v BrandingDetails)`

SetBranding sets Branding field to given value.

### HasBranding

`func (o *Account) HasBranding() bool`

HasBranding returns a boolean if a field has been set.

### GetUsage

`func (o *Account) GetUsage() UsageDetails`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *Account) GetUsageOk() (*UsageDetails, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *Account) SetUsage(v UsageDetails)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *Account) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### GetBilling

`func (o *Account) GetBilling() BillingDetails`

GetBilling returns the Billing field if non-nil, zero value otherwise.

### GetBillingOk

`func (o *Account) GetBillingOk() (*BillingDetails, bool)`

GetBillingOk returns a tuple with the Billing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilling

`func (o *Account) SetBilling(v BillingDetails)`

SetBilling sets Billing field to given value.

### HasBilling

`func (o *Account) HasBilling() bool`

HasBilling returns a boolean if a field has been set.

### GetSending

`func (o *Account) GetSending() SendingDetails`

GetSending returns the Sending field if non-nil, zero value otherwise.

### GetSendingOk

`func (o *Account) GetSendingOk() (*SendingDetails, bool)`

GetSendingOk returns a tuple with the Sending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSending

`func (o *Account) SetSending(v SendingDetails)`

SetSending sets Sending field to given value.

### HasSending

`func (o *Account) HasSending() bool`

HasSending returns a boolean if a field has been set.

### GetFeatures

`func (o *Account) GetFeatures() FeatureDetails`

GetFeatures returns the Features field if non-nil, zero value otherwise.

### GetFeaturesOk

`func (o *Account) GetFeaturesOk() (*FeatureDetails, bool)`

GetFeaturesOk returns a tuple with the Features field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatures

`func (o *Account) SetFeatures(v FeatureDetails)`

SetFeatures sets Features field to given value.

### HasFeatures

`func (o *Account) HasFeatures() bool`

HasFeatures returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


