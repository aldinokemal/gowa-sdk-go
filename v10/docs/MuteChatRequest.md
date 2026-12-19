# MuteChatRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Muted** | **bool** | Whether to mute (true) or unmute (false) the chat | 
**DurationSeconds** | Pointer to **int64** | How long the chat stays muted. Use 28800 for 8 hours, 604800 for 1 week or 0 for always. Omitting this field mutes the chat indefinitely. Ignored when muted is false. | [optional] 

## Methods

### NewMuteChatRequest

`func NewMuteChatRequest(muted bool, ) *MuteChatRequest`

NewMuteChatRequest instantiates a new MuteChatRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMuteChatRequestWithDefaults

`func NewMuteChatRequestWithDefaults() *MuteChatRequest`

NewMuteChatRequestWithDefaults instantiates a new MuteChatRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMuted

`func (o *MuteChatRequest) GetMuted() bool`

GetMuted returns the Muted field if non-nil, zero value otherwise.

### GetMutedOk

`func (o *MuteChatRequest) GetMutedOk() (*bool, bool)`

GetMutedOk returns a tuple with the Muted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuted

`func (o *MuteChatRequest) SetMuted(v bool)`

SetMuted sets Muted field to given value.


### GetDurationSeconds

`func (o *MuteChatRequest) GetDurationSeconds() int64`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *MuteChatRequest) GetDurationSecondsOk() (*int64, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *MuteChatRequest) SetDurationSeconds(v int64)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *MuteChatRequest) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


