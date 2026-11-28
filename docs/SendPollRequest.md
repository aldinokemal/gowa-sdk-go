# SendPollRequest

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
**Phone** | **string** | The WhatsApp phone number to send the poll to, including the &#39;@s.whatsapp.net&#39; suffix. | 
**Question** | **string** | The question for the poll. | 
**Options** | **[]string** | The options for the poll. | 
**MaxAnswer** | **int32** | The maximum number of answers allowed for the poll. | 
**Duration** | Pointer to **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | [optional] 

## Methods

### NewSendPollRequest

`func NewSendPollRequest(phone string, question string, options []string, maxAnswer int32, ) *SendPollRequest`

NewSendPollRequest instantiates a new SendPollRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendPollRequestWithDefaults

`func NewSendPollRequestWithDefaults() *SendPollRequest`

NewSendPollRequestWithDefaults instantiates a new SendPollRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledAt

`func (o *SendPollRequest) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *SendPollRequest) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *SendPollRequest) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *SendPollRequest) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetTimezone

`func (o *SendPollRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SendPollRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SendPollRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SendPollRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetRecurrence

`func (o *SendPollRequest) GetRecurrence() string`

GetRecurrence returns the Recurrence field if non-nil, zero value otherwise.

### GetRecurrenceOk

`func (o *SendPollRequest) GetRecurrenceOk() (*string, bool)`

GetRecurrenceOk returns a tuple with the Recurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrence

`func (o *SendPollRequest) SetRecurrence(v string)`

SetRecurrence sets Recurrence field to given value.

### HasRecurrence

`func (o *SendPollRequest) HasRecurrence() bool`

HasRecurrence returns a boolean if a field has been set.

### GetWeekdays

`func (o *SendPollRequest) GetWeekdays() []int32`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *SendPollRequest) GetWeekdaysOk() (*[]int32, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *SendPollRequest) SetWeekdays(v []int32)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *SendPollRequest) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *SendPollRequest) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *SendPollRequest) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *SendPollRequest) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *SendPollRequest) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetEndAt

`func (o *SendPollRequest) GetEndAt() time.Time`

GetEndAt returns the EndAt field if non-nil, zero value otherwise.

### GetEndAtOk

`func (o *SendPollRequest) GetEndAtOk() (*time.Time, bool)`

GetEndAtOk returns a tuple with the EndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndAt

`func (o *SendPollRequest) SetEndAt(v time.Time)`

SetEndAt sets EndAt field to given value.

### HasEndAt

`func (o *SendPollRequest) HasEndAt() bool`

HasEndAt returns a boolean if a field has been set.

### GetOccurrenceLimit

`func (o *SendPollRequest) GetOccurrenceLimit() int32`

GetOccurrenceLimit returns the OccurrenceLimit field if non-nil, zero value otherwise.

### GetOccurrenceLimitOk

`func (o *SendPollRequest) GetOccurrenceLimitOk() (*int32, bool)`

GetOccurrenceLimitOk returns a tuple with the OccurrenceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceLimit

`func (o *SendPollRequest) SetOccurrenceLimit(v int32)`

SetOccurrenceLimit sets OccurrenceLimit field to given value.

### HasOccurrenceLimit

`func (o *SendPollRequest) HasOccurrenceLimit() bool`

HasOccurrenceLimit returns a boolean if a field has been set.

### GetPhone

`func (o *SendPollRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *SendPollRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *SendPollRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetQuestion

`func (o *SendPollRequest) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *SendPollRequest) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *SendPollRequest) SetQuestion(v string)`

SetQuestion sets Question field to given value.


### GetOptions

`func (o *SendPollRequest) GetOptions() []string`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SendPollRequest) GetOptionsOk() (*[]string, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SendPollRequest) SetOptions(v []string)`

SetOptions sets Options field to given value.


### GetMaxAnswer

`func (o *SendPollRequest) GetMaxAnswer() int32`

GetMaxAnswer returns the MaxAnswer field if non-nil, zero value otherwise.

### GetMaxAnswerOk

`func (o *SendPollRequest) GetMaxAnswerOk() (*int32, bool)`

GetMaxAnswerOk returns a tuple with the MaxAnswer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAnswer

`func (o *SendPollRequest) SetMaxAnswer(v int32)`

SetMaxAnswer sets MaxAnswer field to given value.


### GetDuration

`func (o *SendPollRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *SendPollRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *SendPollRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *SendPollRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


