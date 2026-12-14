# BlastSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Name** | **string** |  | 
**MessageType** | **string** |  | 
**IntervalSeconds** | **int32** |  | 
**ScheduledAt** | **time.Time** | Scheduled start time, or creation time when queued to send now. | 
**CreatedAt** | **time.Time** |  | 
**UpdatedAt** | **time.Time** |  | 
**Status** | [**BlastStatus**](BlastStatus.md) |  | 
**Total** | **int32** |  | 
**Pending** | **int32** |  | 
**Sending** | **int32** |  | 
**Sent** | **int32** |  | 
**Failed** | **int32** |  | 
**Unknown** | **int32** |  | 
**Cancelled** | **int32** |  | 
**LastError** | Pointer to **string** | Most recent error associated with the Blast, when present. | [optional] 

## Methods

### NewBlastSummary

`func NewBlastSummary(id string, name string, messageType string, intervalSeconds int32, scheduledAt time.Time, createdAt time.Time, updatedAt time.Time, status BlastStatus, total int32, pending int32, sending int32, sent int32, failed int32, unknown int32, cancelled int32, ) *BlastSummary`

NewBlastSummary instantiates a new BlastSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastSummaryWithDefaults

`func NewBlastSummaryWithDefaults() *BlastSummary`

NewBlastSummaryWithDefaults instantiates a new BlastSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *BlastSummary) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BlastSummary) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BlastSummary) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *BlastSummary) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *BlastSummary) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *BlastSummary) SetName(v string)`

SetName sets Name field to given value.


### GetMessageType

`func (o *BlastSummary) GetMessageType() string`

GetMessageType returns the MessageType field if non-nil, zero value otherwise.

### GetMessageTypeOk

`func (o *BlastSummary) GetMessageTypeOk() (*string, bool)`

GetMessageTypeOk returns a tuple with the MessageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageType

`func (o *BlastSummary) SetMessageType(v string)`

SetMessageType sets MessageType field to given value.


### GetIntervalSeconds

`func (o *BlastSummary) GetIntervalSeconds() int32`

GetIntervalSeconds returns the IntervalSeconds field if non-nil, zero value otherwise.

### GetIntervalSecondsOk

`func (o *BlastSummary) GetIntervalSecondsOk() (*int32, bool)`

GetIntervalSecondsOk returns a tuple with the IntervalSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalSeconds

`func (o *BlastSummary) SetIntervalSeconds(v int32)`

SetIntervalSeconds sets IntervalSeconds field to given value.


### GetScheduledAt

`func (o *BlastSummary) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *BlastSummary) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *BlastSummary) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.


### GetCreatedAt

`func (o *BlastSummary) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *BlastSummary) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *BlastSummary) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *BlastSummary) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *BlastSummary) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *BlastSummary) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetStatus

`func (o *BlastSummary) GetStatus() BlastStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BlastSummary) GetStatusOk() (*BlastStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BlastSummary) SetStatus(v BlastStatus)`

SetStatus sets Status field to given value.


### GetTotal

`func (o *BlastSummary) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *BlastSummary) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *BlastSummary) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetPending

`func (o *BlastSummary) GetPending() int32`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *BlastSummary) GetPendingOk() (*int32, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *BlastSummary) SetPending(v int32)`

SetPending sets Pending field to given value.


### GetSending

`func (o *BlastSummary) GetSending() int32`

GetSending returns the Sending field if non-nil, zero value otherwise.

### GetSendingOk

`func (o *BlastSummary) GetSendingOk() (*int32, bool)`

GetSendingOk returns a tuple with the Sending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSending

`func (o *BlastSummary) SetSending(v int32)`

SetSending sets Sending field to given value.


### GetSent

`func (o *BlastSummary) GetSent() int32`

GetSent returns the Sent field if non-nil, zero value otherwise.

### GetSentOk

`func (o *BlastSummary) GetSentOk() (*int32, bool)`

GetSentOk returns a tuple with the Sent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSent

`func (o *BlastSummary) SetSent(v int32)`

SetSent sets Sent field to given value.


### GetFailed

`func (o *BlastSummary) GetFailed() int32`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *BlastSummary) GetFailedOk() (*int32, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *BlastSummary) SetFailed(v int32)`

SetFailed sets Failed field to given value.


### GetUnknown

`func (o *BlastSummary) GetUnknown() int32`

GetUnknown returns the Unknown field if non-nil, zero value otherwise.

### GetUnknownOk

`func (o *BlastSummary) GetUnknownOk() (*int32, bool)`

GetUnknownOk returns a tuple with the Unknown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknown

`func (o *BlastSummary) SetUnknown(v int32)`

SetUnknown sets Unknown field to given value.


### GetCancelled

`func (o *BlastSummary) GetCancelled() int32`

GetCancelled returns the Cancelled field if non-nil, zero value otherwise.

### GetCancelledOk

`func (o *BlastSummary) GetCancelledOk() (*int32, bool)`

GetCancelledOk returns a tuple with the Cancelled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelled

`func (o *BlastSummary) SetCancelled(v int32)`

SetCancelled sets Cancelled field to given value.


### GetLastError

`func (o *BlastSummary) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *BlastSummary) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *BlastSummary) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *BlastSummary) HasLastError() bool`

HasLastError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


