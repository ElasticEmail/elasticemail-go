# InboundRouteDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Identifier of the route, a UUID, used in its path. | 
**Name** | **string** | Name the route is listed under, unique on the account. | 
**FilterType** | [**InboundFilterType**](InboundFilterType.md) |  | 
**Filter** | **string** | Pattern the recipient address or subject is matched against, ignoring case. See FilterType for the patterns. | 
**Action** | [**InboundAction**](InboundAction.md) |  | 
**Destination** | Pointer to **string** | Email address mail is forwarded to (ForwardToEmail) or URL it is posted to (NotifyViaHttp, NotifyViaHttpRaw). Absent for Stop. | [optional] 
**Position** | **int32** | Where the route runs among the account&#39;s routes, 1 being first. Every route whose filter matches runs, in this order, until a matching Stop route ends the run. | 

## Methods

### NewInboundRouteDetails

`func NewInboundRouteDetails(id string, name string, filterType InboundFilterType, filter string, action InboundAction, position int32, ) *InboundRouteDetails`

NewInboundRouteDetails instantiates a new InboundRouteDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInboundRouteDetailsWithDefaults

`func NewInboundRouteDetailsWithDefaults() *InboundRouteDetails`

NewInboundRouteDetailsWithDefaults instantiates a new InboundRouteDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *InboundRouteDetails) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *InboundRouteDetails) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *InboundRouteDetails) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *InboundRouteDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InboundRouteDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InboundRouteDetails) SetName(v string)`

SetName sets Name field to given value.


### GetFilterType

`func (o *InboundRouteDetails) GetFilterType() InboundFilterType`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *InboundRouteDetails) GetFilterTypeOk() (*InboundFilterType, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *InboundRouteDetails) SetFilterType(v InboundFilterType)`

SetFilterType sets FilterType field to given value.


### GetFilter

`func (o *InboundRouteDetails) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *InboundRouteDetails) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *InboundRouteDetails) SetFilter(v string)`

SetFilter sets Filter field to given value.


### GetAction

`func (o *InboundRouteDetails) GetAction() InboundAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *InboundRouteDetails) GetActionOk() (*InboundAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *InboundRouteDetails) SetAction(v InboundAction)`

SetAction sets Action field to given value.


### GetDestination

`func (o *InboundRouteDetails) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *InboundRouteDetails) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *InboundRouteDetails) SetDestination(v string)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *InboundRouteDetails) HasDestination() bool`

HasDestination returns a boolean if a field has been set.

### GetPosition

`func (o *InboundRouteDetails) GetPosition() int32`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *InboundRouteDetails) GetPositionOk() (*int32, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *InboundRouteDetails) SetPosition(v int32)`

SetPosition sets Position field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


