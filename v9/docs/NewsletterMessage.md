# NewsletterMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerId** | Pointer to **int32** |  | [optional] 
**MessageId** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Timestamp** | Pointer to **string** |  | [optional] 
**ViewsCount** | Pointer to **int32** | Only reported to channel admins; 0 otherwise | [optional] 
**ForwardsCount** | Pointer to **int32** |  | [optional] 
**ReactionCounts** | Pointer to **map[string]int32** |  | [optional] 
**Text** | Pointer to **string** |  | [optional] 

## Methods

### NewNewsletterMessage

`func NewNewsletterMessage() *NewsletterMessage`

NewNewsletterMessage instantiates a new NewsletterMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterMessageWithDefaults

`func NewNewsletterMessageWithDefaults() *NewsletterMessage`

NewNewsletterMessageWithDefaults instantiates a new NewsletterMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerId

`func (o *NewsletterMessage) GetServerId() int32`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *NewsletterMessage) GetServerIdOk() (*int32, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *NewsletterMessage) SetServerId(v int32)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *NewsletterMessage) HasServerId() bool`

HasServerId returns a boolean if a field has been set.

### GetMessageId

`func (o *NewsletterMessage) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *NewsletterMessage) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *NewsletterMessage) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *NewsletterMessage) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetType

`func (o *NewsletterMessage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NewsletterMessage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NewsletterMessage) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *NewsletterMessage) HasType() bool`

HasType returns a boolean if a field has been set.

### GetTimestamp

`func (o *NewsletterMessage) GetTimestamp() string`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *NewsletterMessage) GetTimestampOk() (*string, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *NewsletterMessage) SetTimestamp(v string)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *NewsletterMessage) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetViewsCount

`func (o *NewsletterMessage) GetViewsCount() int32`

GetViewsCount returns the ViewsCount field if non-nil, zero value otherwise.

### GetViewsCountOk

`func (o *NewsletterMessage) GetViewsCountOk() (*int32, bool)`

GetViewsCountOk returns a tuple with the ViewsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewsCount

`func (o *NewsletterMessage) SetViewsCount(v int32)`

SetViewsCount sets ViewsCount field to given value.

### HasViewsCount

`func (o *NewsletterMessage) HasViewsCount() bool`

HasViewsCount returns a boolean if a field has been set.

### GetForwardsCount

`func (o *NewsletterMessage) GetForwardsCount() int32`

GetForwardsCount returns the ForwardsCount field if non-nil, zero value otherwise.

### GetForwardsCountOk

`func (o *NewsletterMessage) GetForwardsCountOk() (*int32, bool)`

GetForwardsCountOk returns a tuple with the ForwardsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardsCount

`func (o *NewsletterMessage) SetForwardsCount(v int32)`

SetForwardsCount sets ForwardsCount field to given value.

### HasForwardsCount

`func (o *NewsletterMessage) HasForwardsCount() bool`

HasForwardsCount returns a boolean if a field has been set.

### GetReactionCounts

`func (o *NewsletterMessage) GetReactionCounts() map[string]int32`

GetReactionCounts returns the ReactionCounts field if non-nil, zero value otherwise.

### GetReactionCountsOk

`func (o *NewsletterMessage) GetReactionCountsOk() (*map[string]int32, bool)`

GetReactionCountsOk returns a tuple with the ReactionCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReactionCounts

`func (o *NewsletterMessage) SetReactionCounts(v map[string]int32)`

SetReactionCounts sets ReactionCounts field to given value.

### HasReactionCounts

`func (o *NewsletterMessage) HasReactionCounts() bool`

HasReactionCounts returns a boolean if a field has been set.

### GetText

`func (o *NewsletterMessage) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *NewsletterMessage) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *NewsletterMessage) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *NewsletterMessage) HasText() bool`

HasText returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


