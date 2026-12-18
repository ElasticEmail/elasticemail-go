# InboundRouteChanges

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New name, at most 255 characters. Left out or null keeps the current one; a blank name is refused. | [optional] 
**FilterType** | Pointer to [**InboundFilterType**](InboundFilterType.md) |  | [optional] 
**Filter** | Pointer to **string** | New pattern, as InboundRouteToAdd describes. Left out or null keeps the current one. | [optional] 
**Action** | Pointer to [**InboundAction**](InboundAction.md) |  | [optional] 
**Destination** | Pointer to **string** | New destination, as InboundRouteToAdd describes. Left out or null keeps the current one where it suits the action: an email address for ForwardToEmail, a URL for NotifyViaHttp and NotifyViaHttpRaw. | [optional] 

## Methods

### NewInboundRouteChanges

`func NewInboundRouteChanges() *InboundRouteChanges`

NewInboundRouteChanges instantiates a new InboundRouteChanges object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInboundRouteChangesWithDefaults

`func NewInboundRouteChangesWithDefaults() *InboundRouteChanges`

NewInboundRouteChangesWithDefaults instantiates a new InboundRouteChanges object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *InboundRouteChanges) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InboundRouteChanges) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InboundRouteChanges) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *InboundRouteChanges) HasName() bool`

HasName returns a boolean if a field has been set.

### GetFilterType

`func (o *InboundRouteChanges) GetFilterType() InboundFilterType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *InboundRouteChanges) GetFilterTypeOk() (*InboundFilterType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *InboundRouteChanges) SetFilterType(v InboundFilterType)`

SetFilterType sets FilterType field to given value.

### HasFilterType

`func (o *InboundRouteChanges) HasFilterType() bool`

HasFilterType returns a boolean if a field has been set.

### GetFilter

`func (o *InboundRouteChanges) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *InboundRouteChanges) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *InboundRouteChanges) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *InboundRouteChanges) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetAction

`func (o *InboundRouteChanges) GetAction() InboundAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *InboundRouteChanges) GetActionOk() (*InboundAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *InboundRouteChanges) SetAction(v InboundAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *InboundRouteChanges) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetDestination

`func (o *InboundRouteChanges) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *InboundRouteChanges) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *InboundRouteChanges) SetDestination(v string)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *InboundRouteChanges) HasDestination() bool`

HasDestination returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


