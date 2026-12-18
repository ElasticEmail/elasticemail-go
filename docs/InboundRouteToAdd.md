# InboundRouteToAdd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name to list the route under, at most 255 characters, unique on the account. | 
**FilterType** | [**InboundFilterType**](InboundFilterType.md) |  | 
**Filter** | **string** | Pattern to match, at most 255 characters. An EmailAddress filter is an address at one of the account&#39;s domains, such as support@example.com, or one starting with *, such as *@example.com for every address at the domain. The domain is saved in lower case. | 
**Action** | [**InboundAction**](InboundAction.md) |  | 
**Destination** | Pointer to **string** | For ForwardToEmail, the email address to forward to, which the route itself must not match. For NotifyViaHttp and NotifyViaHttpRaw, the absolute http or https URL to post to, which must lead to a public internet address. At most 255 characters. Leave it out for Stop. | [optional] 

## Methods

### NewInboundRouteToAdd

`func NewInboundRouteToAdd(name string, filterType InboundFilterType, filter string, action InboundAction, ) *InboundRouteToAdd`

NewInboundRouteToAdd instantiates a new InboundRouteToAdd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInboundRouteToAddWithDefaults

`func NewInboundRouteToAddWithDefaults() *InboundRouteToAdd`

NewInboundRouteToAddWithDefaults instantiates a new InboundRouteToAdd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *InboundRouteToAdd) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InboundRouteToAdd) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InboundRouteToAdd) SetName(v string)`

SetName sets Name field to given value.


### GetFilterType

`func (o *InboundRouteToAdd) GetFilterType() InboundFilterType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *InboundRouteToAdd) GetFilterTypeOk() (*InboundFilterType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *InboundRouteToAdd) SetFilterType(v InboundFilterType)`

SetFilterType sets FilterType field to given value.


### GetFilter

`func (o *InboundRouteToAdd) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *InboundRouteToAdd) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *InboundRouteToAdd) SetFilter(v string)`

SetFilter sets Filter field to given value.


### GetAction

`func (o *InboundRouteToAdd) GetAction() InboundAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *InboundRouteToAdd) GetActionOk() (*InboundAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *InboundRouteToAdd) SetAction(v InboundAction)`

SetAction sets Action field to given value.


### GetDestination

`func (o *InboundRouteToAdd) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *InboundRouteToAdd) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *InboundRouteToAdd) SetDestination(v string)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *InboundRouteToAdd) HasDestination() bool`

HasDestination returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


