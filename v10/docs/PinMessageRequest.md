# PinMessageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** | Phone number or group JID of the chat containing the message | 
**Duration** | Pointer to **int32** | Requested pin duration in seconds (24 hours, 7 days or 30 days). If omitted, the server uses 604800 (7 days). | [optional] 

## Methods

### NewPinMessageRequest

`func NewPinMessageRequest(phone string, ) *PinMessageRequest`

NewPinMessageRequest instantiates a new PinMessageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPinMessageRequestWithDefaults

`func NewPinMessageRequestWithDefaults() *PinMessageRequest`

NewPinMessageRequestWithDefaults instantiates a new PinMessageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *PinMessageRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *PinMessageRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *PinMessageRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetDuration

`func (o *PinMessageRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *PinMessageRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *PinMessageRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *PinMessageRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


