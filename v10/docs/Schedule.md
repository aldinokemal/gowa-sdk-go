# Schedule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**MessageType** | Pointer to **string** |  | [optional] 
**Phone** | Pointer to **string** |  | [optional] 
**Summary** | Pointer to **string** | Short preview of the message | [optional] 
**Status** | Pointer to **string** | - &#x60;active&#x60;: waiting for its next run - &#x60;running&#x60;: claimed by the worker and sending - &#x60;paused&#x60;: held until resumed - &#x60;completed&#x60;: no runs left - &#x60;failed&#x60;: gave up after retries or a validation error - &#x60;cancelled&#x60;: cancelled by the user  | [optional] 
**ScheduledAt** | Pointer to **time.Time** |  | [optional] 
**NextRunAt** | Pointer to **time.Time** | Omitted when no run is left | [optional] 
**Timezone** | Pointer to **string** |  | [optional] 
**Recurrence** | Pointer to **string** |  | [optional] 
**Weekdays** | Pointer to **[]int32** |  | [optional] 
**DayOfMonth** | Pointer to **int32** |  | [optional] 
**EndAt** | Pointer to **time.Time** |  | [optional] 
**OccurrenceLimit** | Pointer to **int32** |  | [optional] 
**OccurrenceCount** | Pointer to **int32** | Number of successful sends so far | [optional] 
**Attempts** | Pointer to **int32** | Failed attempts for the current run | [optional] 
**LastRunAt** | Pointer to **time.Time** |  | [optional] 
**LastMessageId** | Pointer to **string** |  | [optional] 
**LastError** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewSchedule

`func NewSchedule() *Schedule`

NewSchedule instantiates a new Schedule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleWithDefaults

`func NewScheduleWithDefaults() *Schedule`

NewScheduleWithDefaults instantiates a new Schedule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Schedule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Schedule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Schedule) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Schedule) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMessageType

`func (o *Schedule) GetMessageType() string`

GetMessageType returns the MessageType field if non-nil, zero value otherwise.

### GetMessageTypeOk

`func (o *Schedule) GetMessageTypeOk() (*string, bool)`

GetMessageTypeOk returns a tuple with the MessageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageType

`func (o *Schedule) SetMessageType(v string)`

SetMessageType sets MessageType field to given value.

### HasMessageType

`func (o *Schedule) HasMessageType() bool`

HasMessageType returns a boolean if a field has been set.

### GetPhone

`func (o *Schedule) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *Schedule) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *Schedule) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *Schedule) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetSummary

`func (o *Schedule) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Schedule) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Schedule) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Schedule) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetStatus

`func (o *Schedule) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Schedule) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Schedule) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *Schedule) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetScheduledAt

`func (o *Schedule) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *Schedule) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *Schedule) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *Schedule) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetNextRunAt

`func (o *Schedule) GetNextRunAt() time.Time`

GetNextRunAt returns the NextRunAt field if non-nil, zero value otherwise.

### GetNextRunAtOk

`func (o *Schedule) GetNextRunAtOk() (*time.Time, bool)`

GetNextRunAtOk returns a tuple with the NextRunAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextRunAt

`func (o *Schedule) SetNextRunAt(v time.Time)`

SetNextRunAt sets NextRunAt field to given value.

### HasNextRunAt

`func (o *Schedule) HasNextRunAt() bool`

HasNextRunAt returns a boolean if a field has been set.

### GetTimezone

`func (o *Schedule) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *Schedule) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *Schedule) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *Schedule) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetRecurrence

`func (o *Schedule) GetRecurrence() string`

GetRecurrence returns the Recurrence field if non-nil, zero value otherwise.

### GetRecurrenceOk

`func (o *Schedule) GetRecurrenceOk() (*string, bool)`

GetRecurrenceOk returns a tuple with the Recurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrence

`func (o *Schedule) SetRecurrence(v string)`

SetRecurrence sets Recurrence field to given value.

### HasRecurrence

`func (o *Schedule) HasRecurrence() bool`

HasRecurrence returns a boolean if a field has been set.

### GetWeekdays

`func (o *Schedule) GetWeekdays() []int32`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *Schedule) GetWeekdaysOk() (*[]int32, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *Schedule) SetWeekdays(v []int32)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *Schedule) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *Schedule) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *Schedule) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *Schedule) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *Schedule) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetEndAt

`func (o *Schedule) GetEndAt() time.Time`

GetEndAt returns the EndAt field if non-nil, zero value otherwise.

### GetEndAtOk

`func (o *Schedule) GetEndAtOk() (*time.Time, bool)`

GetEndAtOk returns a tuple with the EndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndAt

`func (o *Schedule) SetEndAt(v time.Time)`

SetEndAt sets EndAt field to given value.

### HasEndAt

`func (o *Schedule) HasEndAt() bool`

HasEndAt returns a boolean if a field has been set.

### GetOccurrenceLimit

`func (o *Schedule) GetOccurrenceLimit() int32`

GetOccurrenceLimit returns the OccurrenceLimit field if non-nil, zero value otherwise.

### GetOccurrenceLimitOk

`func (o *Schedule) GetOccurrenceLimitOk() (*int32, bool)`

GetOccurrenceLimitOk returns a tuple with the OccurrenceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceLimit

`func (o *Schedule) SetOccurrenceLimit(v int32)`

SetOccurrenceLimit sets OccurrenceLimit field to given value.

### HasOccurrenceLimit

`func (o *Schedule) HasOccurrenceLimit() bool`

HasOccurrenceLimit returns a boolean if a field has been set.

### GetOccurrenceCount

`func (o *Schedule) GetOccurrenceCount() int32`

GetOccurrenceCount returns the OccurrenceCount field if non-nil, zero value otherwise.

### GetOccurrenceCountOk

`func (o *Schedule) GetOccurrenceCountOk() (*int32, bool)`

GetOccurrenceCountOk returns a tuple with the OccurrenceCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceCount

`func (o *Schedule) SetOccurrenceCount(v int32)`

SetOccurrenceCount sets OccurrenceCount field to given value.

### HasOccurrenceCount

`func (o *Schedule) HasOccurrenceCount() bool`

HasOccurrenceCount returns a boolean if a field has been set.

### GetAttempts

`func (o *Schedule) GetAttempts() int32`

GetAttempts returns the Attempts field if non-nil, zero value otherwise.

### GetAttemptsOk

`func (o *Schedule) GetAttemptsOk() (*int32, bool)`

GetAttemptsOk returns a tuple with the Attempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempts

`func (o *Schedule) SetAttempts(v int32)`

SetAttempts sets Attempts field to given value.

### HasAttempts

`func (o *Schedule) HasAttempts() bool`

HasAttempts returns a boolean if a field has been set.

### GetLastRunAt

`func (o *Schedule) GetLastRunAt() time.Time`

GetLastRunAt returns the LastRunAt field if non-nil, zero value otherwise.

### GetLastRunAtOk

`func (o *Schedule) GetLastRunAtOk() (*time.Time, bool)`

GetLastRunAtOk returns a tuple with the LastRunAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRunAt

`func (o *Schedule) SetLastRunAt(v time.Time)`

SetLastRunAt sets LastRunAt field to given value.

### HasLastRunAt

`func (o *Schedule) HasLastRunAt() bool`

HasLastRunAt returns a boolean if a field has been set.

### GetLastMessageId

`func (o *Schedule) GetLastMessageId() string`

GetLastMessageId returns the LastMessageId field if non-nil, zero value otherwise.

### GetLastMessageIdOk

`func (o *Schedule) GetLastMessageIdOk() (*string, bool)`

GetLastMessageIdOk returns a tuple with the LastMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastMessageId

`func (o *Schedule) SetLastMessageId(v string)`

SetLastMessageId sets LastMessageId field to given value.

### HasLastMessageId

`func (o *Schedule) HasLastMessageId() bool`

HasLastMessageId returns a boolean if a field has been set.

### GetLastError

`func (o *Schedule) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *Schedule) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *Schedule) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *Schedule) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### GetCreatedAt

`func (o *Schedule) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Schedule) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Schedule) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *Schedule) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *Schedule) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Schedule) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Schedule) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *Schedule) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


