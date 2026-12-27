# VoiceCallDetailsMedia

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RelayPort** | Pointer to **int32** | Relay port that completed the handshake | [optional] 
**Codec** | Pointer to **string** | Outbound audio codec | [optional] 
**PacketsSent** | **int64** | Audio and video RTP packets sent | 
**PacketsReceived** | **int64** | Authenticated RTP packets received | 
**AuthFailures** | **int64** | Media packets that failed authentication | 
**UnknownPayloads** | **int64** | Authenticated RTP packets with an unsupported payload type | 
**LateAudio** | **int64** | Audio dropped as late or duplicate | 
**DecodeFailures** | **int64** | Audio packets the codec could not decode | 

## Methods

### NewVoiceCallDetailsMedia

`func NewVoiceCallDetailsMedia(packetsSent int64, packetsReceived int64, authFailures int64, unknownPayloads int64, lateAudio int64, decodeFailures int64, ) *VoiceCallDetailsMedia`

NewVoiceCallDetailsMedia instantiates a new VoiceCallDetailsMedia object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceCallDetailsMediaWithDefaults

`func NewVoiceCallDetailsMediaWithDefaults() *VoiceCallDetailsMedia`

NewVoiceCallDetailsMediaWithDefaults instantiates a new VoiceCallDetailsMedia object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRelayPort

`func (o *VoiceCallDetailsMedia) GetRelayPort() int32`

GetRelayPort returns the RelayPort field if non-nil, zero value otherwise.

### GetRelayPortOk

`func (o *VoiceCallDetailsMedia) GetRelayPortOk() (*int32, bool)`

GetRelayPortOk returns a tuple with the RelayPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelayPort

`func (o *VoiceCallDetailsMedia) SetRelayPort(v int32)`

SetRelayPort sets RelayPort field to given value.

### HasRelayPort

`func (o *VoiceCallDetailsMedia) HasRelayPort() bool`

HasRelayPort returns a boolean if a field has been set.

### GetCodec

`func (o *VoiceCallDetailsMedia) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *VoiceCallDetailsMedia) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *VoiceCallDetailsMedia) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *VoiceCallDetailsMedia) HasCodec() bool`

HasCodec returns a boolean if a field has been set.

### GetPacketsSent

`func (o *VoiceCallDetailsMedia) GetPacketsSent() int64`

GetPacketsSent returns the PacketsSent field if non-nil, zero value otherwise.

### GetPacketsSentOk

`func (o *VoiceCallDetailsMedia) GetPacketsSentOk() (*int64, bool)`

GetPacketsSentOk returns a tuple with the PacketsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketsSent

`func (o *VoiceCallDetailsMedia) SetPacketsSent(v int64)`

SetPacketsSent sets PacketsSent field to given value.


### GetPacketsReceived

`func (o *VoiceCallDetailsMedia) GetPacketsReceived() int64`

GetPacketsReceived returns the PacketsReceived field if non-nil, zero value otherwise.

### GetPacketsReceivedOk

`func (o *VoiceCallDetailsMedia) GetPacketsReceivedOk() (*int64, bool)`

GetPacketsReceivedOk returns a tuple with the PacketsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketsReceived

`func (o *VoiceCallDetailsMedia) SetPacketsReceived(v int64)`

SetPacketsReceived sets PacketsReceived field to given value.


### GetAuthFailures

`func (o *VoiceCallDetailsMedia) GetAuthFailures() int64`

GetAuthFailures returns the AuthFailures field if non-nil, zero value otherwise.

### GetAuthFailuresOk

`func (o *VoiceCallDetailsMedia) GetAuthFailuresOk() (*int64, bool)`

GetAuthFailuresOk returns a tuple with the AuthFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthFailures

`func (o *VoiceCallDetailsMedia) SetAuthFailures(v int64)`

SetAuthFailures sets AuthFailures field to given value.


### GetUnknownPayloads

`func (o *VoiceCallDetailsMedia) GetUnknownPayloads() int64`

GetUnknownPayloads returns the UnknownPayloads field if non-nil, zero value otherwise.

### GetUnknownPayloadsOk

`func (o *VoiceCallDetailsMedia) GetUnknownPayloadsOk() (*int64, bool)`

GetUnknownPayloadsOk returns a tuple with the UnknownPayloads field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknownPayloads

`func (o *VoiceCallDetailsMedia) SetUnknownPayloads(v int64)`

SetUnknownPayloads sets UnknownPayloads field to given value.


### GetLateAudio

`func (o *VoiceCallDetailsMedia) GetLateAudio() int64`

GetLateAudio returns the LateAudio field if non-nil, zero value otherwise.

### GetLateAudioOk

`func (o *VoiceCallDetailsMedia) GetLateAudioOk() (*int64, bool)`

GetLateAudioOk returns a tuple with the LateAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLateAudio

`func (o *VoiceCallDetailsMedia) SetLateAudio(v int64)`

SetLateAudio sets LateAudio field to given value.


### GetDecodeFailures

`func (o *VoiceCallDetailsMedia) GetDecodeFailures() int64`

GetDecodeFailures returns the DecodeFailures field if non-nil, zero value otherwise.

### GetDecodeFailuresOk

`func (o *VoiceCallDetailsMedia) GetDecodeFailuresOk() (*int64, bool)`

GetDecodeFailuresOk returns a tuple with the DecodeFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecodeFailures

`func (o *VoiceCallDetailsMedia) SetDecodeFailures(v int64)`

SetDecodeFailures sets DecodeFailures field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


