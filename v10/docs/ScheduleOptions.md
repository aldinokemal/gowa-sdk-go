# ScheduleOptions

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

## Methods

### NewScheduleOptions

`func NewScheduleOptions() *ScheduleOptions`

NewScheduleOptions instantiates a new ScheduleOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleOptionsWithDefaults

`func NewScheduleOptionsWithDefaults() *ScheduleOptions`

NewScheduleOptionsWithDefaults instantiates a new ScheduleOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledAt

`func (o *ScheduleOptions) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *ScheduleOptions) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *ScheduleOptions) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *ScheduleOptions) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetTimezone

`func (o *ScheduleOptions) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *ScheduleOptions) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *ScheduleOptions) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *ScheduleOptions) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetRecurrence

`func (o *ScheduleOptions) GetRecurrence() string`

GetRecurrence returns the Recurrence field if non-nil, zero value otherwise.

### GetRecurrenceOk

`func (o *ScheduleOptions) GetRecurrenceOk() (*string, bool)`

GetRecurrenceOk returns a tuple with the Recurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrence

`func (o *ScheduleOptions) SetRecurrence(v string)`

SetRecurrence sets Recurrence field to given value.

### HasRecurrence

`func (o *ScheduleOptions) HasRecurrence() bool`

HasRecurrence returns a boolean if a field has been set.

### GetWeekdays

`func (o *ScheduleOptions) GetWeekdays() []int32`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *ScheduleOptions) GetWeekdaysOk() (*[]int32, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *ScheduleOptions) SetWeekdays(v []int32)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *ScheduleOptions) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *ScheduleOptions) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *ScheduleOptions) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *ScheduleOptions) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *ScheduleOptions) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetEndAt

`func (o *ScheduleOptions) GetEndAt() time.Time`

GetEndAt returns the EndAt field if non-nil, zero value otherwise.

### GetEndAtOk

`func (o *ScheduleOptions) GetEndAtOk() (*time.Time, bool)`

GetEndAtOk returns a tuple with the EndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndAt

`func (o *ScheduleOptions) SetEndAt(v time.Time)`

SetEndAt sets EndAt field to given value.

### HasEndAt

`func (o *ScheduleOptions) HasEndAt() bool`

HasEndAt returns a boolean if a field has been set.

### GetOccurrenceLimit

`func (o *ScheduleOptions) GetOccurrenceLimit() int32`

GetOccurrenceLimit returns the OccurrenceLimit field if non-nil, zero value otherwise.

### GetOccurrenceLimitOk

`func (o *ScheduleOptions) GetOccurrenceLimitOk() (*int32, bool)`

GetOccurrenceLimitOk returns a tuple with the OccurrenceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceLimit

`func (o *ScheduleOptions) SetOccurrenceLimit(v int32)`

SetOccurrenceLimit sets OccurrenceLimit field to given value.

### HasOccurrenceLimit

`func (o *ScheduleOptions) HasOccurrenceLimit() bool`

HasOccurrenceLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


