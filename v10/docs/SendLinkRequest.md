# SendLinkRequest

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
**Link** | Pointer to **string** | Link to send | [optional] 
**PreviewTitle** | Pointer to **string** | A nonempty preview field replaces automatic metadata. Leave all three empty or omit them for automatic previews. | [optional] 
**PreviewDescription** | Pointer to **string** | Description for a custom link preview. | [optional] 
**PreviewThumbnailUrl** | Pointer to **string** | Public HTTP or HTTPS URL for a JPEG, PNG or WebP thumbnail. URLs with user information require HTTPS. | [optional] 
**Caption** | Pointer to **string** | Caption to send | [optional] 
**IsForwarded** | Pointer to **bool** | Whether this is a forwarded message | [optional] 
**Duration** | Pointer to **int32** | Disappearing message duration in seconds. Allowed values: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d). | [optional] 

## Methods

### NewSendLinkRequest

`func NewSendLinkRequest() *SendLinkRequest`

NewSendLinkRequest instantiates a new SendLinkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendLinkRequestWithDefaults

`func NewSendLinkRequestWithDefaults() *SendLinkRequest`

NewSendLinkRequestWithDefaults instantiates a new SendLinkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledAt

`func (o *SendLinkRequest) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *SendLinkRequest) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *SendLinkRequest) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *SendLinkRequest) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetTimezone

`func (o *SendLinkRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SendLinkRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SendLinkRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SendLinkRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetRecurrence

`func (o *SendLinkRequest) GetRecurrence() string`

GetRecurrence returns the Recurrence field if non-nil, zero value otherwise.

### GetRecurrenceOk

`func (o *SendLinkRequest) GetRecurrenceOk() (*string, bool)`

GetRecurrenceOk returns a tuple with the Recurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrence

`func (o *SendLinkRequest) SetRecurrence(v string)`

SetRecurrence sets Recurrence field to given value.

### HasRecurrence

`func (o *SendLinkRequest) HasRecurrence() bool`

HasRecurrence returns a boolean if a field has been set.

### GetWeekdays

`func (o *SendLinkRequest) GetWeekdays() []int32`

GetWeekdays returns the Weekdays field if non-nil, zero value otherwise.

### GetWeekdaysOk

`func (o *SendLinkRequest) GetWeekdaysOk() (*[]int32, bool)`

GetWeekdaysOk returns a tuple with the Weekdays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeekdays

`func (o *SendLinkRequest) SetWeekdays(v []int32)`

SetWeekdays sets Weekdays field to given value.

### HasWeekdays

`func (o *SendLinkRequest) HasWeekdays() bool`

HasWeekdays returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *SendLinkRequest) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *SendLinkRequest) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *SendLinkRequest) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *SendLinkRequest) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetEndAt

`func (o *SendLinkRequest) GetEndAt() time.Time`

GetEndAt returns the EndAt field if non-nil, zero value otherwise.

### GetEndAtOk

`func (o *SendLinkRequest) GetEndAtOk() (*time.Time, bool)`

GetEndAtOk returns a tuple with the EndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndAt

`func (o *SendLinkRequest) SetEndAt(v time.Time)`

SetEndAt sets EndAt field to given value.

### HasEndAt

`func (o *SendLinkRequest) HasEndAt() bool`

HasEndAt returns a boolean if a field has been set.

### GetOccurrenceLimit

`func (o *SendLinkRequest) GetOccurrenceLimit() int32`

GetOccurrenceLimit returns the OccurrenceLimit field if non-nil, zero value otherwise.

### GetOccurrenceLimitOk

`func (o *SendLinkRequest) GetOccurrenceLimitOk() (*int32, bool)`

GetOccurrenceLimitOk returns a tuple with the OccurrenceLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrenceLimit

`func (o *SendLinkRequest) SetOccurrenceLimit(v int32)`

SetOccurrenceLimit sets OccurrenceLimit field to given value.

### HasOccurrenceLimit

`func (o *SendLinkRequest) HasOccurrenceLimit() bool`

HasOccurrenceLimit returns a boolean if a field has been set.

### GetPhone

`func (o *SendLinkRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *SendLinkRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *SendLinkRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *SendLinkRequest) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetLink

`func (o *SendLinkRequest) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *SendLinkRequest) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *SendLinkRequest) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *SendLinkRequest) HasLink() bool`

HasLink returns a boolean if a field has been set.

### GetPreviewTitle

`func (o *SendLinkRequest) GetPreviewTitle() string`

GetPreviewTitle returns the PreviewTitle field if non-nil, zero value otherwise.

### GetPreviewTitleOk

`func (o *SendLinkRequest) GetPreviewTitleOk() (*string, bool)`

GetPreviewTitleOk returns a tuple with the PreviewTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviewTitle

`func (o *SendLinkRequest) SetPreviewTitle(v string)`

SetPreviewTitle sets PreviewTitle field to given value.

### HasPreviewTitle

`func (o *SendLinkRequest) HasPreviewTitle() bool`

HasPreviewTitle returns a boolean if a field has been set.

### GetPreviewDescription

`func (o *SendLinkRequest) GetPreviewDescription() string`

GetPreviewDescription returns the PreviewDescription field if non-nil, zero value otherwise.

### GetPreviewDescriptionOk

`func (o *SendLinkRequest) GetPreviewDescriptionOk() (*string, bool)`

GetPreviewDescriptionOk returns a tuple with the PreviewDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviewDescription

`func (o *SendLinkRequest) SetPreviewDescription(v string)`

SetPreviewDescription sets PreviewDescription field to given value.

### HasPreviewDescription

`func (o *SendLinkRequest) HasPreviewDescription() bool`

HasPreviewDescription returns a boolean if a field has been set.

### GetPreviewThumbnailUrl

`func (o *SendLinkRequest) GetPreviewThumbnailUrl() string`

GetPreviewThumbnailUrl returns the PreviewThumbnailUrl field if non-nil, zero value otherwise.

### GetPreviewThumbnailUrlOk

`func (o *SendLinkRequest) GetPreviewThumbnailUrlOk() (*string, bool)`

GetPreviewThumbnailUrlOk returns a tuple with the PreviewThumbnailUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviewThumbnailUrl

`func (o *SendLinkRequest) SetPreviewThumbnailUrl(v string)`

SetPreviewThumbnailUrl sets PreviewThumbnailUrl field to given value.

### HasPreviewThumbnailUrl

`func (o *SendLinkRequest) HasPreviewThumbnailUrl() bool`

HasPreviewThumbnailUrl returns a boolean if a field has been set.

### GetCaption

`func (o *SendLinkRequest) GetCaption() string`

GetCaption returns the Caption field if non-nil, zero value otherwise.

### GetCaptionOk

`func (o *SendLinkRequest) GetCaptionOk() (*string, bool)`

GetCaptionOk returns a tuple with the Caption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaption

`func (o *SendLinkRequest) SetCaption(v string)`

SetCaption sets Caption field to given value.

### HasCaption

`func (o *SendLinkRequest) HasCaption() bool`

HasCaption returns a boolean if a field has been set.

### GetIsForwarded

`func (o *SendLinkRequest) GetIsForwarded() bool`

GetIsForwarded returns the IsForwarded field if non-nil, zero value otherwise.

### GetIsForwardedOk

`func (o *SendLinkRequest) GetIsForwardedOk() (*bool, bool)`

GetIsForwardedOk returns a tuple with the IsForwarded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsForwarded

`func (o *SendLinkRequest) SetIsForwarded(v bool)`

SetIsForwarded sets IsForwarded field to given value.

### HasIsForwarded

`func (o *SendLinkRequest) HasIsForwarded() bool`

HasIsForwarded returns a boolean if a field has been set.

### GetDuration

`func (o *SendLinkRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *SendLinkRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *SendLinkRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *SendLinkRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


