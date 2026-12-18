# StatisticsSummaryApi5Envelope

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | [**Api5State**](Api5State.md) |  | 
**Data** | [**StatisticsSummary**](StatisticsSummary.md) |  | 
**Blockers** | [**[]Api5Blocker**](Api5Blocker.md) |  | 
**NextSteps** | [**[]Api5NextStep**](Api5NextStep.md) |  | 
**AgentNotes** | [**[]Api5AgentNote**](Api5AgentNote.md) |  | 
**Poll** | Pointer to [**Api5Poll**](Api5Poll.md) |  | [optional] 
**Page** | Pointer to [**Api5Page**](Api5Page.md) |  | [optional] 
**Locale** | **string** |  | 
**Meta** | [**Api5Meta**](Api5Meta.md) |  | 

## Methods

### NewStatisticsSummaryApi5Envelope

`func NewStatisticsSummaryApi5Envelope(state Api5State, data StatisticsSummary, blockers []Api5Blocker, nextSteps []Api5NextStep, agentNotes []Api5AgentNote, locale string, meta Api5Meta, ) *StatisticsSummaryApi5Envelope`

NewStatisticsSummaryApi5Envelope instantiates a new StatisticsSummaryApi5Envelope object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatisticsSummaryApi5EnvelopeWithDefaults

`func NewStatisticsSummaryApi5EnvelopeWithDefaults() *StatisticsSummaryApi5Envelope`

NewStatisticsSummaryApi5EnvelopeWithDefaults instantiates a new StatisticsSummaryApi5Envelope object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *StatisticsSummaryApi5Envelope) GetState() Api5State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *StatisticsSummaryApi5Envelope) GetStateOk() (*Api5State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *StatisticsSummaryApi5Envelope) SetState(v Api5State)`

SetState sets State field to given value.


### GetData

`func (o *StatisticsSummaryApi5Envelope) GetData() StatisticsSummary`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *StatisticsSummaryApi5Envelope) GetDataOk() (*StatisticsSummary, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *StatisticsSummaryApi5Envelope) SetData(v StatisticsSummary)`

SetData sets Data field to given value.


### GetBlockers

`func (o *StatisticsSummaryApi5Envelope) GetBlockers() []Api5Blocker`

GetBlockers returns the Blockers field if non-nil, zero value otherwise.

### GetBlockersOk

`func (o *StatisticsSummaryApi5Envelope) GetBlockersOk() (*[]Api5Blocker, bool)`

GetBlockersOk returns a tuple with the Blockers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockers

`func (o *StatisticsSummaryApi5Envelope) SetBlockers(v []Api5Blocker)`

SetBlockers sets Blockers field to given value.


### GetNextSteps

`func (o *StatisticsSummaryApi5Envelope) GetNextSteps() []Api5NextStep`

GetNextSteps returns the NextSteps field if non-nil, zero value otherwise.

### GetNextStepsOk

`func (o *StatisticsSummaryApi5Envelope) GetNextStepsOk() (*[]Api5NextStep, bool)`

GetNextStepsOk returns a tuple with the NextSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextSteps

`func (o *StatisticsSummaryApi5Envelope) SetNextSteps(v []Api5NextStep)`

SetNextSteps sets NextSteps field to given value.


### GetAgentNotes

`func (o *StatisticsSummaryApi5Envelope) GetAgentNotes() []Api5AgentNote`

GetAgentNotes returns the AgentNotes field if non-nil, zero value otherwise.

### GetAgentNotesOk

`func (o *StatisticsSummaryApi5Envelope) GetAgentNotesOk() (*[]Api5AgentNote, bool)`

GetAgentNotesOk returns a tuple with the AgentNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentNotes

`func (o *StatisticsSummaryApi5Envelope) SetAgentNotes(v []Api5AgentNote)`

SetAgentNotes sets AgentNotes field to given value.


### GetPoll

`func (o *StatisticsSummaryApi5Envelope) GetPoll() Api5Poll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *StatisticsSummaryApi5Envelope) GetPollOk() (*Api5Poll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *StatisticsSummaryApi5Envelope) SetPoll(v Api5Poll)`

SetPoll sets Poll field to given value.

### HasPoll

`func (o *StatisticsSummaryApi5Envelope) HasPoll() bool`

HasPoll returns a boolean if a field has been set.

### GetPage

`func (o *StatisticsSummaryApi5Envelope) GetPage() Api5Page`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *StatisticsSummaryApi5Envelope) GetPageOk() (*Api5Page, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *StatisticsSummaryApi5Envelope) SetPage(v Api5Page)`

SetPage sets Page field to given value.

### HasPage

`func (o *StatisticsSummaryApi5Envelope) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetLocale

`func (o *StatisticsSummaryApi5Envelope) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *StatisticsSummaryApi5Envelope) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *StatisticsSummaryApi5Envelope) SetLocale(v string)`

SetLocale sets Locale field to given value.


### GetMeta

`func (o *StatisticsSummaryApi5Envelope) GetMeta() Api5Meta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *StatisticsSummaryApi5Envelope) GetMetaOk() (*Api5Meta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *StatisticsSummaryApi5Envelope) SetMeta(v Api5Meta)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


