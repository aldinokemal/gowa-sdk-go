# ChatReaction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emoji** | Pointer to **string** | Emoji used in the reaction | [optional] 
**SenderJid** | Pointer to **string** | JID of the user who reacted | [optional] 
**SenderDisplayName** | Pointer to **string** | Human-readable sender label resolved dynamically when this response is produced, not stored with the reaction. For other senders, it prefers the saved contact full name, then the stored contact push name, business name, JID user part, and raw JID. For the active account, it prefers the device display name (falling back to the stored account push name), account JID user part, account JID, sender JID user part, and raw sender JID. A contact rename can therefore change the label returned for historical reactions. &#x60;sender_jid&#x60; remains the stable sender identifier. | [optional] 
**IsFromMe** | Pointer to **bool** | Whether the reaction was made by the current user | [optional] 
**Timestamp** | Pointer to **time.Time** | When the reaction was received | [optional] 

## Methods

### NewChatReaction

`func NewChatReaction() *ChatReaction`

NewChatReaction instantiates a new ChatReaction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatReactionWithDefaults

`func NewChatReactionWithDefaults() *ChatReaction`

NewChatReactionWithDefaults instantiates a new ChatReaction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmoji

`func (o *ChatReaction) GetEmoji() string`

GetEmoji returns the Emoji field if non-nil, zero value otherwise.

### GetEmojiOk

`func (o *ChatReaction) GetEmojiOk() (*string, bool)`

GetEmojiOk returns a tuple with the Emoji field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmoji

`func (o *ChatReaction) SetEmoji(v string)`

SetEmoji sets Emoji field to given value.

### HasEmoji

`func (o *ChatReaction) HasEmoji() bool`

HasEmoji returns a boolean if a field has been set.

### GetSenderJid

`func (o *ChatReaction) GetSenderJid() string`

GetSenderJid returns the SenderJid field if non-nil, zero value otherwise.

### GetSenderJidOk

`func (o *ChatReaction) GetSenderJidOk() (*string, bool)`

GetSenderJidOk returns a tuple with the SenderJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderJid

`func (o *ChatReaction) SetSenderJid(v string)`

SetSenderJid sets SenderJid field to given value.

### HasSenderJid

`func (o *ChatReaction) HasSenderJid() bool`

HasSenderJid returns a boolean if a field has been set.

### GetSenderDisplayName

`func (o *ChatReaction) GetSenderDisplayName() string`

GetSenderDisplayName returns the SenderDisplayName field if non-nil, zero value otherwise.

### GetSenderDisplayNameOk

`func (o *ChatReaction) GetSenderDisplayNameOk() (*string, bool)`

GetSenderDisplayNameOk returns a tuple with the SenderDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderDisplayName

`func (o *ChatReaction) SetSenderDisplayName(v string)`

SetSenderDisplayName sets SenderDisplayName field to given value.

### HasSenderDisplayName

`func (o *ChatReaction) HasSenderDisplayName() bool`

HasSenderDisplayName returns a boolean if a field has been set.

### GetIsFromMe

`func (o *ChatReaction) GetIsFromMe() bool`

GetIsFromMe returns the IsFromMe field if non-nil, zero value otherwise.

### GetIsFromMeOk

`func (o *ChatReaction) GetIsFromMeOk() (*bool, bool)`

GetIsFromMeOk returns a tuple with the IsFromMe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsFromMe

`func (o *ChatReaction) SetIsFromMe(v bool)`

SetIsFromMe sets IsFromMe field to given value.

### HasIsFromMe

`func (o *ChatReaction) HasIsFromMe() bool`

HasIsFromMe returns a boolean if a field has been set.

### GetTimestamp

`func (o *ChatReaction) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ChatReaction) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ChatReaction) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ChatReaction) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


