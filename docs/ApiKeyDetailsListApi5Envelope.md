# ApiKeyDetailsListApi5Envelope

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | [**Api5State**](Api5State.md) |  | 
**Data** | [**[]ApiKeyDetails**](ApiKeyDetails.md) |  | 
**Blockers** | [**[]Api5Blocker**](Api5Blocker.md) |  | 
**NextSteps** | [**[]Api5NextStep**](Api5NextStep.md) |  | 
**AgentNotes** | [**[]Api5AgentNote**](Api5AgentNote.md) |  | 
**Poll** | Pointer to [**Api5Poll**](Api5Poll.md) |  | [optional] 
**Page** | Pointer to [**Api5Page**](Api5Page.md) |  | [optional] 
**Locale** | **string** |  | 
**Meta** | [**Api5Meta**](Api5Meta.md) |  | 

## Methods

### NewApiKeyDetailsListApi5Envelope

`func NewApiKeyDetailsListApi5Envelope(state Api5State, data []ApiKeyDetails, blockers []Api5Blocker, nextSteps []Api5NextStep, agentNotes []Api5AgentNote, locale string, meta Api5Meta, ) *ApiKeyDetailsListApi5Envelope`

NewApiKeyDetailsListApi5Envelope instantiates a new ApiKeyDetailsListApi5Envelope object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiKeyDetailsListApi5EnvelopeWithDefaults

`func NewApiKeyDetailsListApi5EnvelopeWithDefaults() *ApiKeyDetailsListApi5Envelope`

NewApiKeyDetailsListApi5EnvelopeWithDefaults instantiates a new ApiKeyDetailsListApi5Envelope object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *ApiKeyDetailsListApi5Envelope) GetState() Api5State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ApiKeyDetailsListApi5Envelope) GetStateOk() (*Api5State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ApiKeyDetailsListApi5Envelope) SetState(v Api5State)`

SetState sets State field to given value.


### GetData

`func (o *ApiKeyDetailsListApi5Envelope) GetData() []ApiKeyDetails`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ApiKeyDetailsListApi5Envelope) GetDataOk() (*[]ApiKeyDetails, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ApiKeyDetailsListApi5Envelope) SetData(v []ApiKeyDetails)`

SetData sets Data field to given value.


### GetBlockers

`func (o *ApiKeyDetailsListApi5Envelope) GetBlockers() []Api5Blocker`

GetBlockers returns the Blockers field if non-nil, zero value otherwise.

### GetBlockersOk

`func (o *ApiKeyDetailsListApi5Envelope) GetBlockersOk() (*[]Api5Blocker, bool)`

GetBlockersOk returns a tuple with the Blockers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockers

`func (o *ApiKeyDetailsListApi5Envelope) SetBlockers(v []Api5Blocker)`

SetBlockers sets Blockers field to given value.


### GetNextSteps

`func (o *ApiKeyDetailsListApi5Envelope) GetNextSteps() []Api5NextStep`

GetNextSteps returns the NextSteps field if non-nil, zero value otherwise.

### GetNextStepsOk

`func (o *ApiKeyDetailsListApi5Envelope) GetNextStepsOk() (*[]Api5NextStep, bool)`

GetNextStepsOk returns a tuple with the NextSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextSteps

`func (o *ApiKeyDetailsListApi5Envelope) SetNextSteps(v []Api5NextStep)`

SetNextSteps sets NextSteps field to given value.


### GetAgentNotes

`func (o *ApiKeyDetailsListApi5Envelope) GetAgentNotes() []Api5AgentNote`

GetAgentNotes returns the AgentNotes field if non-nil, zero value otherwise.

### GetAgentNotesOk

`func (o *ApiKeyDetailsListApi5Envelope) GetAgentNotesOk() (*[]Api5AgentNote, bool)`

GetAgentNotesOk returns a tuple with the AgentNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentNotes

`func (o *ApiKeyDetailsListApi5Envelope) SetAgentNotes(v []Api5AgentNote)`

SetAgentNotes sets AgentNotes field to given value.


### GetPoll

`func (o *ApiKeyDetailsListApi5Envelope) GetPoll() Api5Poll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *ApiKeyDetailsListApi5Envelope) GetPollOk() (*Api5Poll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *ApiKeyDetailsListApi5Envelope) SetPoll(v Api5Poll)`

SetPoll sets Poll field to given value.

### HasPoll

`func (o *ApiKeyDetailsListApi5Envelope) HasPoll() bool`

HasPoll returns a boolean if a field has been set.

### GetPage

`func (o *ApiKeyDetailsListApi5Envelope) GetPage() Api5Page`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ApiKeyDetailsListApi5Envelope) GetPageOk() (*Api5Page, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ApiKeyDetailsListApi5Envelope) SetPage(v Api5Page)`

SetPage sets Page field to given value.

### HasPage

`func (o *ApiKeyDetailsListApi5Envelope) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetLocale

`func (o *ApiKeyDetailsListApi5Envelope) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *ApiKeyDetailsListApi5Envelope) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *ApiKeyDetailsListApi5Envelope) SetLocale(v string)`

SetLocale sets Locale field to given value.


### GetMeta

`func (o *ApiKeyDetailsListApi5Envelope) GetMeta() Api5Meta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ApiKeyDetailsListApi5Envelope) GetMetaOk() (*Api5Meta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ApiKeyDetailsListApi5Envelope) SetMeta(v Api5Meta)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


