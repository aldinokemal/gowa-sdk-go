# BlastRecipient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Row** | **int32** | The physical CSV line where the row starts. | 
**Phone** | **string** | International phone number normalized to digits. | 
**Message** | **string** | Rendered message or caption. | 
**Status** | [**BlastRecipientStatus**](BlastRecipientStatus.md) |  | 
**MessageId** | Pointer to **string** | WhatsApp message ID, when available. | [optional] 
**LastError** | Pointer to **string** | Most recent recipient error, when present. | [optional] 
**SentAt** | Pointer to **time.Time** | UTC time on the GOWA server when the send finished with a WhatsApp acknowledgement. Only present for &#x60;sent&#x60; rows. Delivery and read receipts are separate. | [optional] 

## Methods

### NewBlastRecipient

`func NewBlastRecipient(row int32, phone string, message string, status BlastRecipientStatus, ) *BlastRecipient`

NewBlastRecipient instantiates a new BlastRecipient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastRecipientWithDefaults

`func NewBlastRecipientWithDefaults() *BlastRecipient`

NewBlastRecipientWithDefaults instantiates a new BlastRecipient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRow

`func (o *BlastRecipient) GetRow() int32`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *BlastRecipient) GetRowOk() (*int32, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *BlastRecipient) SetRow(v int32)`

SetRow sets Row field to given value.


### GetPhone

`func (o *BlastRecipient) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *BlastRecipient) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *BlastRecipient) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetMessage

`func (o *BlastRecipient) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *BlastRecipient) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *BlastRecipient) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetStatus

`func (o *BlastRecipient) GetStatus() BlastRecipientStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BlastRecipient) GetStatusOk() (*BlastRecipientStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BlastRecipient) SetStatus(v BlastRecipientStatus)`

SetStatus sets Status field to given value.


### GetMessageId

`func (o *BlastRecipient) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *BlastRecipient) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *BlastRecipient) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *BlastRecipient) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetLastError

`func (o *BlastRecipient) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *BlastRecipient) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *BlastRecipient) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *BlastRecipient) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### GetSentAt

`func (o *BlastRecipient) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *BlastRecipient) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *BlastRecipient) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *BlastRecipient) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


