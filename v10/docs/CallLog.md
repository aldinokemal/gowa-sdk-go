# CallLog

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Stored record identifier (&#x60;call:&#x60; prefix plus the call id) | [optional] 
**ChatJid** | Pointer to **string** | Chat the call belongs to (group JID for group calls) | [optional] 
**SenderJid** | Pointer to **string** | JID of the caller | [optional] 
**Timestamp** | Pointer to **time.Time** | When the call offer was received | [optional] 
**IsFromMe** | Pointer to **bool** | Always false today; only incoming calls are recorded | [optional] 
**CallMetadata** | Pointer to [**CallLogCallMetadata**](CallLogCallMetadata.md) |  | [optional] 

## Methods

### NewCallLog

`func NewCallLog() *CallLog`

NewCallLog instantiates a new CallLog object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallLogWithDefaults

`func NewCallLogWithDefaults() *CallLog`

NewCallLogWithDefaults instantiates a new CallLog object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CallLog) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CallLog) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CallLog) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CallLog) HasId() bool`

HasId returns a boolean if a field has been set.

### GetChatJid

`func (o *CallLog) GetChatJid() string`

GetChatJid returns the ChatJid field if non-nil, zero value otherwise.

### GetChatJidOk

`func (o *CallLog) GetChatJidOk() (*string, bool)`

GetChatJidOk returns a tuple with the ChatJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatJid

`func (o *CallLog) SetChatJid(v string)`

SetChatJid sets ChatJid field to given value.

### HasChatJid

`func (o *CallLog) HasChatJid() bool`

HasChatJid returns a boolean if a field has been set.

### GetSenderJid

`func (o *CallLog) GetSenderJid() string`

GetSenderJid returns the SenderJid field if non-nil, zero value otherwise.

### GetSenderJidOk

`func (o *CallLog) GetSenderJidOk() (*string, bool)`

GetSenderJidOk returns a tuple with the SenderJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderJid

`func (o *CallLog) SetSenderJid(v string)`

SetSenderJid sets SenderJid field to given value.

### HasSenderJid

`func (o *CallLog) HasSenderJid() bool`

HasSenderJid returns a boolean if a field has been set.

### GetTimestamp

`func (o *CallLog) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *CallLog) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *CallLog) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *CallLog) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetIsFromMe

`func (o *CallLog) GetIsFromMe() bool`

GetIsFromMe returns the IsFromMe field if non-nil, zero value otherwise.

### GetIsFromMeOk

`func (o *CallLog) GetIsFromMeOk() (*bool, bool)`

GetIsFromMeOk returns a tuple with the IsFromMe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsFromMe

`func (o *CallLog) SetIsFromMe(v bool)`

SetIsFromMe sets IsFromMe field to given value.

### HasIsFromMe

`func (o *CallLog) HasIsFromMe() bool`

HasIsFromMe returns a boolean if a field has been set.

### GetCallMetadata

`func (o *CallLog) GetCallMetadata() CallLogCallMetadata`

GetCallMetadata returns the CallMetadata field if non-nil, zero value otherwise.

### GetCallMetadataOk

`func (o *CallLog) GetCallMetadataOk() (*CallLogCallMetadata, bool)`

GetCallMetadataOk returns a tuple with the CallMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallMetadata

`func (o *CallLog) SetCallMetadata(v CallLogCallMetadata)`

SetCallMetadata sets CallMetadata field to given value.

### HasCallMetadata

`func (o *CallLog) HasCallMetadata() bool`

HasCallMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


