# BrandingDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PaymentFormUrl** | Pointer to **string** | URL form for payments. | [optional] 
**LogoUrl** | Pointer to **string** | URL to your logo image. | [optional] 
**Website** | Pointer to **string** | HTTP address of your website. | [optional] 
**AddLogoToSubAccountsEmails** | Pointer to **bool** |  | [optional] 
**EnablePrivateBranding** | Pointer to **bool** | True: Turn on or off ability to send mails under your brand. Otherwise, false | [optional] 
**EnablePrivateBrandingCustomHeader** | Pointer to **bool** |  | [optional] 
**SupportLink** | Pointer to **string** | Address to your support. | [optional] 
**PrivateBrandingUrl** | Pointer to **string** | Subdomain for your rebranded service | [optional] 
**PrivateBrandingCustomHeader** | Pointer to **string** |  | [optional] 

## Methods

### NewBrandingDetails

`func NewBrandingDetails() *BrandingDetails`

NewBrandingDetails instantiates a new BrandingDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBrandingDetailsWithDefaults

`func NewBrandingDetailsWithDefaults() *BrandingDetails`

NewBrandingDetailsWithDefaults instantiates a new BrandingDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaymentFormUrl

`func (o *BrandingDetails) GetPaymentFormUrl() string`

GetPaymentFormUrl returns the PaymentFormUrl field if non-nil, zero value otherwise.

### GetPaymentFormUrlOk

`func (o *BrandingDetails) GetPaymentFormUrlOk() (*string, bool)`

GetPaymentFormUrlOk returns a tuple with the PaymentFormUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentFormUrl

`func (o *BrandingDetails) SetPaymentFormUrl(v string)`

SetPaymentFormUrl sets PaymentFormUrl field to given value.

### HasPaymentFormUrl

`func (o *BrandingDetails) HasPaymentFormUrl() bool`

HasPaymentFormUrl returns a boolean if a field has been set.

### GetLogoUrl

`func (o *BrandingDetails) GetLogoUrl() string`

GetLogoUrl returns the LogoUrl field if non-nil, zero value otherwise.

### GetLogoUrlOk

`func (o *BrandingDetails) GetLogoUrlOk() (*string, bool)`

GetLogoUrlOk returns a tuple with the LogoUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogoUrl

`func (o *BrandingDetails) SetLogoUrl(v string)`

SetLogoUrl sets LogoUrl field to given value.

### HasLogoUrl

`func (o *BrandingDetails) HasLogoUrl() bool`

HasLogoUrl returns a boolean if a field has been set.

### GetWebsite

`func (o *BrandingDetails) GetWebsite() string`

GetWebsite returns the Website field if non-nil, zero value otherwise.

### GetWebsiteOk

`func (o *BrandingDetails) GetWebsiteOk() (*string, bool)`

GetWebsiteOk returns a tuple with the Website field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsite

`func (o *BrandingDetails) SetWebsite(v string)`

SetWebsite sets Website field to given value.

### HasWebsite

`func (o *BrandingDetails) HasWebsite() bool`

HasWebsite returns a boolean if a field has been set.

### GetAddLogoToSubAccountsEmails

`func (o *BrandingDetails) GetAddLogoToSubAccountsEmails() bool`

GetAddLogoToSubAccountsEmails returns the AddLogoToSubAccountsEmails field if non-nil, zero value otherwise.

### GetAddLogoToSubAccountsEmailsOk

`func (o *BrandingDetails) GetAddLogoToSubAccountsEmailsOk() (*bool, bool)`

GetAddLogoToSubAccountsEmailsOk returns a tuple with the AddLogoToSubAccountsEmails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddLogoToSubAccountsEmails

`func (o *BrandingDetails) SetAddLogoToSubAccountsEmails(v bool)`

SetAddLogoToSubAccountsEmails sets AddLogoToSubAccountsEmails field to given value.

### HasAddLogoToSubAccountsEmails

`func (o *BrandingDetails) HasAddLogoToSubAccountsEmails() bool`

HasAddLogoToSubAccountsEmails returns a boolean if a field has been set.

### GetEnablePrivateBranding

`func (o *BrandingDetails) GetEnablePrivateBranding() bool`

GetEnablePrivateBranding returns the EnablePrivateBranding field if non-nil, zero value otherwise.

### GetEnablePrivateBrandingOk

`func (o *BrandingDetails) GetEnablePrivateBrandingOk() (*bool, bool)`

GetEnablePrivateBrandingOk returns a tuple with the EnablePrivateBranding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnablePrivateBranding

`func (o *BrandingDetails) SetEnablePrivateBranding(v bool)`

SetEnablePrivateBranding sets EnablePrivateBranding field to given value.

### HasEnablePrivateBranding

`func (o *BrandingDetails) HasEnablePrivateBranding() bool`

HasEnablePrivateBranding returns a boolean if a field has been set.

### GetEnablePrivateBrandingCustomHeader

`func (o *BrandingDetails) GetEnablePrivateBrandingCustomHeader() bool`

GetEnablePrivateBrandingCustomHeader returns the EnablePrivateBrandingCustomHeader field if non-nil, zero value otherwise.

### GetEnablePrivateBrandingCustomHeaderOk

`func (o *BrandingDetails) GetEnablePrivateBrandingCustomHeaderOk() (*bool, bool)`

GetEnablePrivateBrandingCustomHeaderOk returns a tuple with the EnablePrivateBrandingCustomHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnablePrivateBrandingCustomHeader

`func (o *BrandingDetails) SetEnablePrivateBrandingCustomHeader(v bool)`

SetEnablePrivateBrandingCustomHeader sets EnablePrivateBrandingCustomHeader field to given value.

### HasEnablePrivateBrandingCustomHeader

`func (o *BrandingDetails) HasEnablePrivateBrandingCustomHeader() bool`

HasEnablePrivateBrandingCustomHeader returns a boolean if a field has been set.

### GetSupportLink

`func (o *BrandingDetails) GetSupportLink() string`

GetSupportLink returns the SupportLink field if non-nil, zero value otherwise.

### GetSupportLinkOk

`func (o *BrandingDetails) GetSupportLinkOk() (*string, bool)`

GetSupportLinkOk returns a tuple with the SupportLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLink

`func (o *BrandingDetails) SetSupportLink(v string)`

SetSupportLink sets SupportLink field to given value.

### HasSupportLink

`func (o *BrandingDetails) HasSupportLink() bool`

HasSupportLink returns a boolean if a field has been set.

### GetPrivateBrandingUrl

`func (o *BrandingDetails) GetPrivateBrandingUrl() string`

GetPrivateBrandingUrl returns the PrivateBrandingUrl field if non-nil, zero value otherwise.

### GetPrivateBrandingUrlOk

`func (o *BrandingDetails) GetPrivateBrandingUrlOk() (*string, bool)`

GetPrivateBrandingUrlOk returns a tuple with the PrivateBrandingUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateBrandingUrl

`func (o *BrandingDetails) SetPrivateBrandingUrl(v string)`

SetPrivateBrandingUrl sets PrivateBrandingUrl field to given value.

### HasPrivateBrandingUrl

`func (o *BrandingDetails) HasPrivateBrandingUrl() bool`

HasPrivateBrandingUrl returns a boolean if a field has been set.

### GetPrivateBrandingCustomHeader

`func (o *BrandingDetails) GetPrivateBrandingCustomHeader() string`

GetPrivateBrandingCustomHeader returns the PrivateBrandingCustomHeader field if non-nil, zero value otherwise.

### GetPrivateBrandingCustomHeaderOk

`func (o *BrandingDetails) GetPrivateBrandingCustomHeaderOk() (*string, bool)`

GetPrivateBrandingCustomHeaderOk returns a tuple with the PrivateBrandingCustomHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateBrandingCustomHeader

`func (o *BrandingDetails) SetPrivateBrandingCustomHeader(v string)`

SetPrivateBrandingCustomHeader sets PrivateBrandingCustomHeader field to given value.

### HasPrivateBrandingCustomHeader

`func (o *BrandingDetails) HasPrivateBrandingCustomHeader() bool`

HasPrivateBrandingCustomHeader returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


