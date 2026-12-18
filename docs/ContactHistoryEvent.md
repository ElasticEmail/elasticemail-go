# ContactHistoryEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EventType** | [**ContactHistoryEventType**](ContactHistoryEventType.md) |  | 
**EventDate** | **time.Time** | When it happened. | 
**ChannelName** | Pointer to **string** | The name of the channel or campaign of the email the event concerns, when there is one. | [optional] 
**TemplateName** | Pointer to **string** | The name of the template of the email the event concerns, when it is known. | [optional] 
**IPAddress** | Pointer to **string** | The IP address the event came from, when recorded. | [optional] 
**Country** | Pointer to **string** | The country the event came from, when known. | [optional] 
**Data** | Pointer to **string** | More about the event, when recorded. | [optional] 

## Methods

### NewContactHistoryEvent

`func NewContactHistoryEvent(eventType ContactHistoryEventType, eventDate time.Time, ) *ContactHistoryEvent`

NewContactHistoryEvent instantiates a new ContactHistoryEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContactHistoryEventWithDefaults

`func NewContactHistoryEventWithDefaults() *ContactHistoryEvent`

NewContactHistoryEventWithDefaults instantiates a new ContactHistoryEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEventType

`func (o *ContactHistoryEvent) GetEventType() ContactHistoryEventType`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *ContactHistoryEvent) GetEventTypeOk() (*ContactHistoryEventType, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *ContactHistoryEvent) SetEventType(v ContactHistoryEventType)`

SetEventType sets EventType field to given value.


### GetEventDate

`func (o *ContactHistoryEvent) GetEventDate() time.Time`

GetEventDate returns the EventDate field if non-nil, zero value otherwise.

### GetEventDateOk

`func (o *ContactHistoryEvent) GetEventDateOk() (*time.Time, bool)`

GetEventDateOk returns a tuple with the EventDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventDate

`func (o *ContactHistoryEvent) SetEventDate(v time.Time)`

SetEventDate sets EventDate field to given value.


### GetChannelName

`func (o *ContactHistoryEvent) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *ContactHistoryEvent) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *ContactHistoryEvent) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.

### HasChannelName

`func (o *ContactHistoryEvent) HasChannelName() bool`

HasChannelName returns a boolean if a field has been set.

### GetTemplateName

`func (o *ContactHistoryEvent) GetTemplateName() string`

GetTemplateName returns the TemplateName field if non-nil, zero value otherwise.

### GetTemplateNameOk

`func (o *ContactHistoryEvent) GetTemplateNameOk() (*string, bool)`

GetTemplateNameOk returns a tuple with the TemplateName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateName

`func (o *ContactHistoryEvent) SetTemplateName(v string)`

SetTemplateName sets TemplateName field to given value.

### HasTemplateName

`func (o *ContactHistoryEvent) HasTemplateName() bool`

HasTemplateName returns a boolean if a field has been set.

### GetIPAddress

`func (o *ContactHistoryEvent) GetIPAddress() string`

GetIPAddress returns the IPAddress field if non-nil, zero value otherwise.

### GetIPAddressOk

`func (o *ContactHistoryEvent) GetIPAddressOk() (*string, bool)`

GetIPAddressOk returns a tuple with the IPAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIPAddress

`func (o *ContactHistoryEvent) SetIPAddress(v string)`

SetIPAddress sets IPAddress field to given value.

### HasIPAddress

`func (o *ContactHistoryEvent) HasIPAddress() bool`

HasIPAddress returns a boolean if a field has been set.

### GetCountry

`func (o *ContactHistoryEvent) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *ContactHistoryEvent) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *ContactHistoryEvent) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *ContactHistoryEvent) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetData

`func (o *ContactHistoryEvent) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ContactHistoryEvent) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ContactHistoryEvent) SetData(v string)`

SetData sets Data field to given value.

### HasData

`func (o *ContactHistoryEvent) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


