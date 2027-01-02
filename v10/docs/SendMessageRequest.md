# SendMessageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScheduledAt** | Pointer to **time.Time** | RFC3339 time of the first send. Must be in the future. The first send always happens at this time, even if it falls outside &#x60;weekdays&#x60; or &#x60;day_of_month&#x60;; those set the repeats that follow. | [optional] 
**Timezone** | Pointer to **string** | IANA timezone used to compute recurring runs. Required when scheduled_at is set. | [optional] 
**Recurrence** | Pointer to **string** | How often to repeat the send | [optional] [default to "once"]
**Weekdays** | Pointer to **[]int32** | Days to send on, 0&#x3D;Sunday through 6&#x3D;Saturday. Required when recurrence is weekly. | [optional] 
**DayOfMonth** | Pointer to **int32** | Day of the month to send on, clamped to the month&#39;s last day. Required when recurrence is monthly. | [optional] 
**EndAt** | Pointer to **time.Time** | Recurring only. No sends happen after this time; must be after scheduled_at. | [optional] 
**OccurrenceLimit** | Pointer to **int32** | Recurring only. Stop after this many sends. | [optional] 
**Phone** | Pointer to **string** | Phone number with country code | [optional] 
**Message** | Pointer to **string** | Message to send | [optional] 
**ReplyMessageId** | Pointer to **string** | Message ID that you want reply | [optional] 
**IsForwarded** | Pointer to **bool** | Whether this is a forwarded message | [optional] 
**Duration** | Pointer to **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | [optional] 
**Mentions** | Pointer to **[]string** | List of phone numbers to mention (ghost mentions - no @ required in message text). Use special keyword \&quot;@everyone\&quot; to mention all group participants.  | [optional] 
**BackgroundColor** | Pointer to **string** | Background color of a text status. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;. | [optional] 
**TextColor** | Pointer to **string** | Text color of a text status. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;. | [optional] 
**Font** | Pointer to **string** | Font of a text status. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;. | [optional] 
**AllowReshare** | Pointer to **bool** | Show the reshare button to status viewers. Requires &#x60;phone&#x60; to be &#x60;status@broadcast&#x60; or &#x60;as_group_status&#x60;; GOWA rejects the field for an ordinary message. | [optional] 
**AsGroupStatus** | Pointer to **bool** | Post as a status of the group in &#x60;phone&#x60; instead of a chat message. Only members of that group can see it, and it expires after 24 hours. Requires a group JID and cannot be combined with &#x60;duration&#x60; or &#x60;reply_message_id&#x60;. In a group where only admins can send messages, the account must be an admin. Otherwise GOWA answers 403 with &#x60;GROUP_ADMIN_REQUIRED&#x60;. Check &#x60;group_status&#x60; in &#x60;/app/info&#x60; first; older servers ignore this field and send an ordinary message to the group. | [optional] 

## Methods

### NewSendMessageRequest

`func NewSendMessageRequest() *SendMessageRequest`

NewSendMessageRequest instantiates a new SendMessageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendMessageRequestWithDefaults

`func NewSendMessageRequestWithDefaults() *SendMessageRequest`

NewSendMessageRequestWithDefaults instantiates a new SendMessageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledAt

`func (o *SendMessageRequest) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *SendMessageRequest) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *SendMessageRequest) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *SendMessageRequest) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetTimezone

`func (o *SendMessageRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SendMessageRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SendMessageRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SendMessageRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetRecurrence

`func (o *SendMessageRequest) GetRecurrence() string`

GetRecurrence returns the Recurrence field if non-nil, zero value otherwise.

### GetRecurrenceOk

`func (o *SendMessageRequest) GetRecurrenceOk() (*string, bool)`

GetRecurrenceOk returns a tuple with the Recurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrence

`func (o *SendMessageRequest) SetRecurrence(v string)`

SetRecurrence sets Recurrence field to given value.

### HasRecurrence

`func (o *SendMessageRequest) HasRecurrence() bool`

HasRecurrence returns a boolean if a field has been set.

### GetWeekdays

`func (o *SendMessageRequest) GetWeekdays() []int32`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *SendMessageRequest) GetWeekdaysOk() (*[]int32, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *SendMessageRequest) SetWeekdays(v []int32)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *SendMessageRequest) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *SendMessageRequest) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *SendMessageRequest) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *SendMessageRequest) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *SendMessageRequest) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetEndAt

`func (o *SendMessageRequest) GetEndAt() time.Time`

GetEndAt returns the EndAt field if non-nil, zero value otherwise.

### GetEndAtOk

`func (o *SendMessageRequest) GetEndAtOk() (*time.Time, bool)`

GetEndAtOk returns a tuple with the EndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndAt

`func (o *SendMessageRequest) SetEndAt(v time.Time)`

SetEndAt sets EndAt field to given value.

### HasEndAt

`func (o *SendMessageRequest) HasEndAt() bool`

HasEndAt returns a boolean if a field has been set.

### GetOccurrenceLimit

`func (o *SendMessageRequest) GetOccurrenceLimit() int32`

GetOccurrenceLimit returns the OccurrenceLimit field if non-nil, zero value otherwise.

### GetOccurrenceLimitOk

`func (o *SendMessageRequest) GetOccurrenceLimitOk() (*int32, bool)`

GetOccurrenceLimitOk returns a tuple with the OccurrenceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceLimit

`func (o *SendMessageRequest) SetOccurrenceLimit(v int32)`

SetOccurrenceLimit sets OccurrenceLimit field to given value.

### HasOccurrenceLimit

`func (o *SendMessageRequest) HasOccurrenceLimit() bool`

HasOccurrenceLimit returns a boolean if a field has been set.

### GetPhone

`func (o *SendMessageRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *SendMessageRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *SendMessageRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *SendMessageRequest) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetMessage

`func (o *SendMessageRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SendMessageRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SendMessageRequest) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SendMessageRequest) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetReplyMessageId

`func (o *SendMessageRequest) GetReplyMessageId() string`

GetReplyMessageId returns the ReplyMessageId field if non-nil, zero value otherwise.

### GetReplyMessageIdOk

`func (o *SendMessageRequest) GetReplyMessageIdOk() (*string, bool)`

GetReplyMessageIdOk returns a tuple with the ReplyMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplyMessageId

`func (o *SendMessageRequest) SetReplyMessageId(v string)`

SetReplyMessageId sets ReplyMessageId field to given value.

### HasReplyMessageId

`func (o *SendMessageRequest) HasReplyMessageId() bool`

HasReplyMessageId returns a boolean if a field has been set.

### GetIsForwarded

`func (o *SendMessageRequest) GetIsForwarded() bool`

GetIsForwarded returns the IsForwarded field if non-nil, zero value otherwise.

### GetIsForwardedOk

`func (o *SendMessageRequest) GetIsForwardedOk() (*bool, bool)`

GetIsForwardedOk returns a tuple with the IsForwarded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsForwarded

`func (o *SendMessageRequest) SetIsForwarded(v bool)`

SetIsForwarded sets IsForwarded field to given value.

### HasIsForwarded

`func (o *SendMessageRequest) HasIsForwarded() bool`

HasIsForwarded returns a boolean if a field has been set.

### GetDuration

`func (o *SendMessageRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *SendMessageRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *SendMessageRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *SendMessageRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetMentions

`func (o *SendMessageRequest) GetMentions() []string`

GetMentions returns the Mentions field if non-nil, zero value otherwise.

### GetMentionsOk

`func (o *SendMessageRequest) GetMentionsOk() (*[]string, bool)`

GetMentionsOk returns a tuple with the Mentions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMentions

`func (o *SendMessageRequest) SetMentions(v []string)`

SetMentions sets Mentions field to given value.

### HasMentions

`func (o *SendMessageRequest) HasMentions() bool`

HasMentions returns a boolean if a field has been set.

### GetBackgroundColor

`func (o *SendMessageRequest) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *SendMessageRequest) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *SendMessageRequest) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *SendMessageRequest) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetTextColor

`func (o *SendMessageRequest) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *SendMessageRequest) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *SendMessageRequest) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *SendMessageRequest) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### GetFont

`func (o *SendMessageRequest) GetFont() string`

GetFont returns the Font field if non-nil, zero value otherwise.

### GetFontOk

`func (o *SendMessageRequest) GetFontOk() (*string, bool)`

GetFontOk returns a tuple with the Font field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFont

`func (o *SendMessageRequest) SetFont(v string)`

SetFont sets Font field to given value.

### HasFont

`func (o *SendMessageRequest) HasFont() bool`

HasFont returns a boolean if a field has been set.

### GetAllowReshare

`func (o *SendMessageRequest) GetAllowReshare() bool`

GetAllowReshare returns the AllowReshare field if non-nil, zero value otherwise.

### GetAllowReshareOk

`func (o *SendMessageRequest) GetAllowReshareOk() (*bool, bool)`

GetAllowReshareOk returns a tuple with the AllowReshare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowReshare

`func (o *SendMessageRequest) SetAllowReshare(v bool)`

SetAllowReshare sets AllowReshare field to given value.

### HasAllowReshare

`func (o *SendMessageRequest) HasAllowReshare() bool`

HasAllowReshare returns a boolean if a field has been set.

### GetAsGroupStatus

`func (o *SendMessageRequest) GetAsGroupStatus() bool`

GetAsGroupStatus returns the AsGroupStatus field if non-nil, zero value otherwise.

### GetAsGroupStatusOk

`func (o *SendMessageRequest) GetAsGroupStatusOk() (*bool, bool)`

GetAsGroupStatusOk returns a tuple with the AsGroupStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsGroupStatus

`func (o *SendMessageRequest) SetAsGroupStatus(v bool)`

SetAsGroupStatus sets AsGroupStatus field to given value.

### HasAsGroupStatus

`func (o *SendMessageRequest) HasAsGroupStatus() bool`

HasAsGroupStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


