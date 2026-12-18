# ContactConsent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConsentDate** | Pointer to **NullableTime** | When the contact gave consent. | [optional] 
**ConsentIP** | Pointer to **string** | The IP address the contact gave consent from. | [optional] 
**ConsentTracking** | Pointer to [**ConsentTracking**](ConsentTracking.md) |  | [optional] 

## Methods

### NewContactConsent

`func NewContactConsent() *ContactConsent`

NewContactConsent instantiates a new ContactConsent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactConsentWithDefaults

`func NewContactConsentWithDefaults() *ContactConsent`

NewContactConsentWithDefaults instantiates a new ContactConsent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConsentDate

`func (o *ContactConsent) GetConsentDate() time.Time`

GetConsentDate returns the ConsentDate field if non-nil, zero value otherwise.

### GetConsentDateOk

`func (o *ContactConsent) GetConsentDateOk() (*time.Time, bool)`

GetConsentDateOk returns a tuple with the ConsentDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsentDate

`func (o *ContactConsent) SetConsentDate(v time.Time)`

SetConsentDate sets ConsentDate field to given value.

### HasConsentDate

`func (o *ContactConsent) HasConsentDate() bool`

HasConsentDate returns a boolean if a field has been set.

### SetConsentDateNil

`func (o *ContactConsent) SetConsentDateNil(b bool)`

 SetConsentDateNil sets the value for ConsentDate to be an explicit nil

### UnsetConsentDate
`func (o *ContactConsent) UnsetConsentDate()`

UnsetConsentDate ensures that no value is present for ConsentDate, not even an explicit nil
### GetConsentIP

`func (o *ContactConsent) GetConsentIP() string`

GetConsentIP returns the ConsentIP field if non-nil, zero value otherwise.

### GetConsentIPOk

`func (o *ContactConsent) GetConsentIPOk() (*string, bool)`

GetConsentIPOk returns a tuple with the ConsentIP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsentIP

`func (o *ContactConsent) SetConsentIP(v string)`

SetConsentIP sets ConsentIP field to given value.

### HasConsentIP

`func (o *ContactConsent) HasConsentIP() bool`

HasConsentIP returns a boolean if a field has been set.

### GetConsentTracking

`func (o *ContactConsent) GetConsentTracking() ConsentTracking`

GetConsentTracking returns the ConsentTracking field if non-nil, zero value otherwise.

### GetConsentTrackingOk

`func (o *ContactConsent) GetConsentTrackingOk() (*ConsentTracking, bool)`

GetConsentTrackingOk returns a tuple with the ConsentTracking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsentTracking

`func (o *ContactConsent) SetConsentTracking(v ConsentTracking)`

SetConsentTracking sets ConsentTracking field to given value.

### HasConsentTracking

`func (o *ContactConsent) HasConsentTracking() bool`

HasConsentTracking returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


