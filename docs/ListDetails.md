# ListDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The list&#39;s name, unique among the account&#39;s lists and segments. | 
**PublicListID** | Pointer to **NullableString** | The list&#39;s public identifier, which sign-up forms and unsubscribe pages use to refer to the list. | [optional] 
**DateAdded** | **time.Time** | When the list was created. | 
**AllowUnsubscribe** | **bool** | Whether the unsubscribe page lets a recipient leave only this list, rather than unsubscribe from all email. | 

## Methods

### NewListDetails

`func NewListDetails(name string, dateAdded time.Time, allowUnsubscribe bool, ) *ListDetails`

NewListDetails instantiates a new ListDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListDetailsWithDefaults

`func NewListDetailsWithDefaults() *ListDetails`

NewListDetailsWithDefaults instantiates a new ListDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ListDetails) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ListDetails) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ListDetails) SetName(v string)`

SetName sets Name field to given value.


### GetPublicListID

`func (o *ListDetails) GetPublicListID() string`

GetPublicListID returns the PublicListID field if non-nil, zero value otherwise.

### GetPublicListIDOk

`func (o *ListDetails) GetPublicListIDOk() (*string, bool)`

GetPublicListIDOk returns a tuple with the PublicListID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicListID

`func (o *ListDetails) SetPublicListID(v string)`

SetPublicListID sets PublicListID field to given value.

### HasPublicListID

`func (o *ListDetails) HasPublicListID() bool`

HasPublicListID returns a boolean if a field has been set.

### SetPublicListIDNil

`func (o *ListDetails) SetPublicListIDNil(b bool)`

 SetPublicListIDNil sets the value for PublicListID to be an explicit nil

### UnsetPublicListID
`func (o *ListDetails) UnsetPublicListID()`

UnsetPublicListID ensures that no value is present for PublicListID, not even an explicit nil
### GetDateAdded

`func (o *ListDetails) GetDateAdded() time.Time`

GetDateAdded returns the DateAdded field if non-nil, zero value otherwise.

### GetDateAddedOk

`func (o *ListDetails) GetDateAddedOk() (*time.Time, bool)`

GetDateAddedOk returns a tuple with the DateAdded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAdded

`func (o *ListDetails) SetDateAdded(v time.Time)`

SetDateAdded sets DateAdded field to given value.


### GetAllowUnsubscribe

`func (o *ListDetails) GetAllowUnsubscribe() bool`

GetAllowUnsubscribe returns the AllowUnsubscribe field if non-nil, zero value otherwise.

### GetAllowUnsubscribeOk

`func (o *ListDetails) GetAllowUnsubscribeOk() (*bool, bool)`

GetAllowUnsubscribeOk returns a tuple with the AllowUnsubscribe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsubscribe

`func (o *ListDetails) SetAllowUnsubscribe(v bool)`

SetAllowUnsubscribe sets AllowUnsubscribe field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


