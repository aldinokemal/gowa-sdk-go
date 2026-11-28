# SendResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MessageId** | Pointer to **string** | Omitted for scheduled sends | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**ScheduleId** | Pointer to **string** | Scheduled sends only. Use it with the /send/schedules routes. | [optional] 
**ScheduledAt** | Pointer to **time.Time** | Scheduled sends only. The first send time. | [optional] 
**NextRunAt** | Pointer to **time.Time** | Scheduled sends only. When the worker sends next. | [optional] 

## Methods

### NewSendResponseResults

`func NewSendResponseResults() *SendResponseResults`

NewSendResponseResults instantiates a new SendResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendResponseResultsWithDefaults

`func NewSendResponseResultsWithDefaults() *SendResponseResults`

NewSendResponseResultsWithDefaults instantiates a new SendResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessageId

`func (o *SendResponseResults) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *SendResponseResults) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *SendResponseResults) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *SendResponseResults) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetStatus

`func (o *SendResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SendResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SendResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SendResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetScheduleId

`func (o *SendResponseResults) GetScheduleId() string`

GetScheduleId returns the ScheduleId field if non-nil, zero value otherwise.

### GetScheduleIdOk

`func (o *SendResponseResults) GetScheduleIdOk() (*string, bool)`

GetScheduleIdOk returns a tuple with the ScheduleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleId

`func (o *SendResponseResults) SetScheduleId(v string)`

SetScheduleId sets ScheduleId field to given value.

### HasScheduleId

`func (o *SendResponseResults) HasScheduleId() bool`

HasScheduleId returns a boolean if a field has been set.

### GetScheduledAt

`func (o *SendResponseResults) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *SendResponseResults) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *SendResponseResults) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *SendResponseResults) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetNextRunAt

`func (o *SendResponseResults) GetNextRunAt() time.Time`

GetNextRunAt returns the NextRunAt field if non-nil, zero value otherwise.

### GetNextRunAtOk

`func (o *SendResponseResults) GetNextRunAtOk() (*time.Time, bool)`

GetNextRunAtOk returns a tuple with the NextRunAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextRunAt

`func (o *SendResponseResults) SetNextRunAt(v time.Time)`

SetNextRunAt sets NextRunAt field to given value.

### HasNextRunAt

`func (o *SendResponseResults) HasNextRunAt() bool`

HasNextRunAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


