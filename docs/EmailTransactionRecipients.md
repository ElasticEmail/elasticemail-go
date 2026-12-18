# EmailTransactionRecipients

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pending** | **[]string** | Recipients still waiting to be sent or retried. | 
**Delivered** | **[]string** | Recipients that were delivered. | 
**Opened** | **[]string** | Recipients that opened the email. | 
**Clicked** | **[]string** | Recipients that clicked a link. | 
**Unsubscribed** | **[]string** | Recipients that unsubscribed. | 
**AbuseReports** | **[]string** | Recipients that reported the email as spam. | 

## Methods

### NewEmailTransactionRecipients

`func NewEmailTransactionRecipients(pending []string, delivered []string, opened []string, clicked []string, unsubscribed []string, abuseReports []string, ) *EmailTransactionRecipients`

NewEmailTransactionRecipients instantiates a new EmailTransactionRecipients object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmailTransactionRecipientsWithDefaults

`func NewEmailTransactionRecipientsWithDefaults() *EmailTransactionRecipients`

NewEmailTransactionRecipientsWithDefaults instantiates a new EmailTransactionRecipients object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPending

`func (o *EmailTransactionRecipients) GetPending() []string`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *EmailTransactionRecipients) GetPendingOk() (*[]string, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *EmailTransactionRecipients) SetPending(v []string)`

SetPending sets Pending field to given value.


### GetDelivered

`func (o *EmailTransactionRecipients) GetDelivered() []string`

GetDelivered returns the Delivered field if non-nil, zero value otherwise.

### GetDeliveredOk

`func (o *EmailTransactionRecipients) GetDeliveredOk() (*[]string, bool)`

GetDeliveredOk returns a tuple with the Delivered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelivered

`func (o *EmailTransactionRecipients) SetDelivered(v []string)`

SetDelivered sets Delivered field to given value.


### GetOpened

`func (o *EmailTransactionRecipients) GetOpened() []string`

GetOpened returns the Opened field if non-nil, zero value otherwise.

### GetOpenedOk

`func (o *EmailTransactionRecipients) GetOpenedOk() (*[]string, bool)`

GetOpenedOk returns a tuple with the Opened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpened

`func (o *EmailTransactionRecipients) SetOpened(v []string)`

SetOpened sets Opened field to given value.


### GetClicked

`func (o *EmailTransactionRecipients) GetClicked() []string`

GetClicked returns the Clicked field if non-nil, zero value otherwise.

### GetClickedOk

`func (o *EmailTransactionRecipients) GetClickedOk() (*[]string, bool)`

GetClickedOk returns a tuple with the Clicked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicked

`func (o *EmailTransactionRecipients) SetClicked(v []string)`

SetClicked sets Clicked field to given value.


### GetUnsubscribed

`func (o *EmailTransactionRecipients) GetUnsubscribed() []string`

GetUnsubscribed returns the Unsubscribed field if non-nil, zero value otherwise.

### GetUnsubscribedOk

`func (o *EmailTransactionRecipients) GetUnsubscribedOk() (*[]string, bool)`

GetUnsubscribedOk returns a tuple with the Unsubscribed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsubscribed

`func (o *EmailTransactionRecipients) SetUnsubscribed(v []string)`

SetUnsubscribed sets Unsubscribed field to given value.


### GetAbuseReports

`func (o *EmailTransactionRecipients) GetAbuseReports() []string`

GetAbuseReports returns the AbuseReports field if non-nil, zero value otherwise.

### GetAbuseReportsOk

`func (o *EmailTransactionRecipients) GetAbuseReportsOk() (*[]string, bool)`

GetAbuseReportsOk returns a tuple with the AbuseReports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbuseReports

`func (o *EmailTransactionRecipients) SetAbuseReports(v []string)`

SetAbuseReports sets AbuseReports field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


