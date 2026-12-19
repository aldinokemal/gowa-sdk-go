# MuteChatResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**ChatJid** | Pointer to **string** |  | [optional] 
**Muted** | Pointer to **bool** |  | [optional] 
**DurationSeconds** | Pointer to **int64** |  | [optional] 
**MutedUntil** | Pointer to **time.Time** | End of a timed mute. Omitted when the chat is muted always or unmuted. | [optional] 

## Methods

### NewMuteChatResponseResults

`func NewMuteChatResponseResults() *MuteChatResponseResults`

NewMuteChatResponseResults instantiates a new MuteChatResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMuteChatResponseResultsWithDefaults

`func NewMuteChatResponseResultsWithDefaults() *MuteChatResponseResults`

NewMuteChatResponseResultsWithDefaults instantiates a new MuteChatResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *MuteChatResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MuteChatResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MuteChatResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *MuteChatResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *MuteChatResponseResults) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *MuteChatResponseResults) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *MuteChatResponseResults) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *MuteChatResponseResults) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetChatJid

`func (o *MuteChatResponseResults) GetChatJid() string`

GetChatJid returns the ChatJid field if non-nil, zero value otherwise.

### GetChatJidOk

`func (o *MuteChatResponseResults) GetChatJidOk() (*string, bool)`

GetChatJidOk returns a tuple with the ChatJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatJid

`func (o *MuteChatResponseResults) SetChatJid(v string)`

SetChatJid sets ChatJid field to given value.

### HasChatJid

`func (o *MuteChatResponseResults) HasChatJid() bool`

HasChatJid returns a boolean if a field has been set.

### GetMuted

`func (o *MuteChatResponseResults) GetMuted() bool`

GetMuted returns the Muted field if non-nil, zero value otherwise.

### GetMutedOk

`func (o *MuteChatResponseResults) GetMutedOk() (*bool, bool)`

GetMutedOk returns a tuple with the Muted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuted

`func (o *MuteChatResponseResults) SetMuted(v bool)`

SetMuted sets Muted field to given value.

### HasMuted

`func (o *MuteChatResponseResults) HasMuted() bool`

HasMuted returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *MuteChatResponseResults) GetDurationSeconds() int64`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *MuteChatResponseResults) GetDurationSecondsOk() (*int64, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *MuteChatResponseResults) SetDurationSeconds(v int64)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *MuteChatResponseResults) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetMutedUntil

`func (o *MuteChatResponseResults) GetMutedUntil() time.Time`

GetMutedUntil returns the MutedUntil field if non-nil, zero value otherwise.

### GetMutedUntilOk

`func (o *MuteChatResponseResults) GetMutedUntilOk() (*time.Time, bool)`

GetMutedUntilOk returns a tuple with the MutedUntil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMutedUntil

`func (o *MuteChatResponseResults) SetMutedUntil(v time.Time)`

SetMutedUntil sets MutedUntil field to given value.

### HasMutedUntil

`func (o *MuteChatResponseResults) HasMutedUntil() bool`

HasMutedUntil returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


