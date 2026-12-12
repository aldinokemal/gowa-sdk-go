# RequestChatHistoryResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**ChatJid** | Pointer to **string** |  | [optional] 
**RequestedCount** | Pointer to **int32** |  | [optional] 
**AnchorMessageId** | Pointer to **string** |  | [optional] 
**AnchorTimestamp** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewRequestChatHistoryResponseResults

`func NewRequestChatHistoryResponseResults() *RequestChatHistoryResponseResults`

NewRequestChatHistoryResponseResults instantiates a new RequestChatHistoryResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestChatHistoryResponseResultsWithDefaults

`func NewRequestChatHistoryResponseResultsWithDefaults() *RequestChatHistoryResponseResults`

NewRequestChatHistoryResponseResultsWithDefaults instantiates a new RequestChatHistoryResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *RequestChatHistoryResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RequestChatHistoryResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RequestChatHistoryResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RequestChatHistoryResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetChatJid

`func (o *RequestChatHistoryResponseResults) GetChatJid() string`

GetChatJid returns the ChatJid field if non-nil, zero value otherwise.

### GetChatJidOk

`func (o *RequestChatHistoryResponseResults) GetChatJidOk() (*string, bool)`

GetChatJidOk returns a tuple with the ChatJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatJid

`func (o *RequestChatHistoryResponseResults) SetChatJid(v string)`

SetChatJid sets ChatJid field to given value.

### HasChatJid

`func (o *RequestChatHistoryResponseResults) HasChatJid() bool`

HasChatJid returns a boolean if a field has been set.

### GetRequestedCount

`func (o *RequestChatHistoryResponseResults) GetRequestedCount() int32`

GetRequestedCount returns the RequestedCount field if non-nil, zero value otherwise.

### GetRequestedCountOk

`func (o *RequestChatHistoryResponseResults) GetRequestedCountOk() (*int32, bool)`

GetRequestedCountOk returns a tuple with the RequestedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestedCount

`func (o *RequestChatHistoryResponseResults) SetRequestedCount(v int32)`

SetRequestedCount sets RequestedCount field to given value.

### HasRequestedCount

`func (o *RequestChatHistoryResponseResults) HasRequestedCount() bool`

HasRequestedCount returns a boolean if a field has been set.

### GetAnchorMessageId

`func (o *RequestChatHistoryResponseResults) GetAnchorMessageId() string`

GetAnchorMessageId returns the AnchorMessageId field if non-nil, zero value otherwise.

### GetAnchorMessageIdOk

`func (o *RequestChatHistoryResponseResults) GetAnchorMessageIdOk() (*string, bool)`

GetAnchorMessageIdOk returns a tuple with the AnchorMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnchorMessageId

`func (o *RequestChatHistoryResponseResults) SetAnchorMessageId(v string)`

SetAnchorMessageId sets AnchorMessageId field to given value.

### HasAnchorMessageId

`func (o *RequestChatHistoryResponseResults) HasAnchorMessageId() bool`

HasAnchorMessageId returns a boolean if a field has been set.

### GetAnchorTimestamp

`func (o *RequestChatHistoryResponseResults) GetAnchorTimestamp() time.Time`

GetAnchorTimestamp returns the AnchorTimestamp field if non-nil, zero value otherwise.

### GetAnchorTimestampOk

`func (o *RequestChatHistoryResponseResults) GetAnchorTimestampOk() (*time.Time, bool)`

GetAnchorTimestampOk returns a tuple with the AnchorTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnchorTimestamp

`func (o *RequestChatHistoryResponseResults) SetAnchorTimestamp(v time.Time)`

SetAnchorTimestamp sets AnchorTimestamp field to given value.

### HasAnchorTimestamp

`func (o *RequestChatHistoryResponseResults) HasAnchorTimestamp() bool`

HasAnchorTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


