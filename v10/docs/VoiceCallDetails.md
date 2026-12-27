# VoiceCallDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndReason** | Pointer to **string** | Why the call ended. Set once it has ended. Treat a new value like unknown. Known values are local_hangup, local_reject, no_answer, no_media, browser_disconnected, signaling_failed, worker_failed, peer_ended, declined, server_error, relay_refused, relay_timeout, media_lost, unsupported_media and unknown.  | [optional] 
**EndCode** | Pointer to **string** | WhatsApp&#39;s own reason or error code, when there is one | [optional] 
**Media** | Pointer to [**VoiceCallDetailsMedia**](VoiceCallDetailsMedia.md) |  | [optional] 

## Methods

### NewVoiceCallDetails

`func NewVoiceCallDetails() *VoiceCallDetails`

NewVoiceCallDetails instantiates a new VoiceCallDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceCallDetailsWithDefaults

`func NewVoiceCallDetailsWithDefaults() *VoiceCallDetails`

NewVoiceCallDetailsWithDefaults instantiates a new VoiceCallDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndReason

`func (o *VoiceCallDetails) GetEndReason() string`

GetEndReason returns the EndReason field if non-nil, zero value otherwise.

### GetEndReasonOk

`func (o *VoiceCallDetails) GetEndReasonOk() (*string, bool)`

GetEndReasonOk returns a tuple with the EndReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndReason

`func (o *VoiceCallDetails) SetEndReason(v string)`

SetEndReason sets EndReason field to given value.

### HasEndReason

`func (o *VoiceCallDetails) HasEndReason() bool`

HasEndReason returns a boolean if a field has been set.

### GetEndCode

`func (o *VoiceCallDetails) GetEndCode() string`

GetEndCode returns the EndCode field if non-nil, zero value otherwise.

### GetEndCodeOk

`func (o *VoiceCallDetails) GetEndCodeOk() (*string, bool)`

GetEndCodeOk returns a tuple with the EndCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndCode

`func (o *VoiceCallDetails) SetEndCode(v string)`

SetEndCode sets EndCode field to given value.

### HasEndCode

`func (o *VoiceCallDetails) HasEndCode() bool`

HasEndCode returns a boolean if a field has been set.

### GetMedia

`func (o *VoiceCallDetails) GetMedia() VoiceCallDetailsMedia`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *VoiceCallDetails) GetMediaOk() (*VoiceCallDetailsMedia, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *VoiceCallDetails) SetMedia(v VoiceCallDetailsMedia)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *VoiceCallDetails) HasMedia() bool`

HasMedia returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


