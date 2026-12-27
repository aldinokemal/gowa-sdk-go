# VoiceCallResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallId** | Pointer to **string** |  | [optional] 
**PeerJid** | Pointer to **string** | JID of the other participant | [optional] 
**Video** | Pointer to **bool** | Whether this call or incoming offer includes video | [optional] [default to false]
**AudioToken** | Pointer to **string** | Only returned on start or answer with browser_audio enabled. Never logged or returned by status. | [optional] [readonly] 
**VideoToken** | Pointer to **string** | Only returned on start or answer with video enabled. Send once as the first text message on /call/video. | [optional] [readonly] 
**MediaToken** | Pointer to **string** | Returned only on start or answer with media_control enabled. Use as X-Call-Token. | [optional] [readonly] 
**Playing** | Pointer to **bool** | Audio clip queued or playing | [optional] [default to false]
**Recording** | Pointer to **bool** | Currently capturing both channels | [optional] [default to false]
**RecordingReady** | Pointer to **bool** | The completed WAV is available to the media token holder | [optional] [default to false]
**Direction** | Pointer to **string** |  | [optional] 
**State** | **string** | Connecting means acceptance. Active means GOWA has received decoded audio or an H.264 access unit. | 
**ReceivedFrames** | **int32** | Decoded audio frames delivered after acceptance | 
**ReceivedVideoFrames** | Pointer to **int32** | Received H.264 access units. This count does not confirm browser decoding or display. | [optional] 
**AudioDetected** | **bool** | A sample exceeded 1% of full scale. Background noise can also trigger this. | 
**Details** | Pointer to [**VoiceCallDetails**](VoiceCallDetails.md) |  | [optional] 

## Methods

### NewVoiceCallResponseResults

`func NewVoiceCallResponseResults(state string, receivedFrames int32, audioDetected bool, ) *VoiceCallResponseResults`

NewVoiceCallResponseResults instantiates a new VoiceCallResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceCallResponseResultsWithDefaults

`func NewVoiceCallResponseResultsWithDefaults() *VoiceCallResponseResults`

NewVoiceCallResponseResultsWithDefaults instantiates a new VoiceCallResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallId

`func (o *VoiceCallResponseResults) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *VoiceCallResponseResults) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *VoiceCallResponseResults) SetCallId(v string)`

SetCallId sets CallId field to given value.

### HasCallId

`func (o *VoiceCallResponseResults) HasCallId() bool`

HasCallId returns a boolean if a field has been set.

### GetPeerJid

`func (o *VoiceCallResponseResults) GetPeerJid() string`

GetPeerJid returns the PeerJid field if non-nil, zero value otherwise.

### GetPeerJidOk

`func (o *VoiceCallResponseResults) GetPeerJidOk() (*string, bool)`

GetPeerJidOk returns a tuple with the PeerJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeerJid

`func (o *VoiceCallResponseResults) SetPeerJid(v string)`

SetPeerJid sets PeerJid field to given value.

### HasPeerJid

`func (o *VoiceCallResponseResults) HasPeerJid() bool`

HasPeerJid returns a boolean if a field has been set.

### GetVideo

`func (o *VoiceCallResponseResults) GetVideo() bool`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *VoiceCallResponseResults) GetVideoOk() (*bool, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *VoiceCallResponseResults) SetVideo(v bool)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *VoiceCallResponseResults) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetAudioToken

`func (o *VoiceCallResponseResults) GetAudioToken() string`

GetAudioToken returns the AudioToken field if non-nil, zero value otherwise.

### GetAudioTokenOk

`func (o *VoiceCallResponseResults) GetAudioTokenOk() (*string, bool)`

GetAudioTokenOk returns a tuple with the AudioToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioToken

`func (o *VoiceCallResponseResults) SetAudioToken(v string)`

SetAudioToken sets AudioToken field to given value.

### HasAudioToken

`func (o *VoiceCallResponseResults) HasAudioToken() bool`

HasAudioToken returns a boolean if a field has been set.

### GetVideoToken

`func (o *VoiceCallResponseResults) GetVideoToken() string`

GetVideoToken returns the VideoToken field if non-nil, zero value otherwise.

### GetVideoTokenOk

`func (o *VoiceCallResponseResults) GetVideoTokenOk() (*string, bool)`

GetVideoTokenOk returns a tuple with the VideoToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoToken

`func (o *VoiceCallResponseResults) SetVideoToken(v string)`

SetVideoToken sets VideoToken field to given value.

### HasVideoToken

`func (o *VoiceCallResponseResults) HasVideoToken() bool`

HasVideoToken returns a boolean if a field has been set.

### GetMediaToken

`func (o *VoiceCallResponseResults) GetMediaToken() string`

GetMediaToken returns the MediaToken field if non-nil, zero value otherwise.

### GetMediaTokenOk

`func (o *VoiceCallResponseResults) GetMediaTokenOk() (*string, bool)`

GetMediaTokenOk returns a tuple with the MediaToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaToken

`func (o *VoiceCallResponseResults) SetMediaToken(v string)`

SetMediaToken sets MediaToken field to given value.

### HasMediaToken

`func (o *VoiceCallResponseResults) HasMediaToken() bool`

HasMediaToken returns a boolean if a field has been set.

### GetPlaying

`func (o *VoiceCallResponseResults) GetPlaying() bool`

GetPlaying returns the Playing field if non-nil, zero value otherwise.

### GetPlayingOk

`func (o *VoiceCallResponseResults) GetPlayingOk() (*bool, bool)`

GetPlayingOk returns a tuple with the Playing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaying

`func (o *VoiceCallResponseResults) SetPlaying(v bool)`

SetPlaying sets Playing field to given value.

### HasPlaying

`func (o *VoiceCallResponseResults) HasPlaying() bool`

HasPlaying returns a boolean if a field has been set.

### GetRecording

`func (o *VoiceCallResponseResults) GetRecording() bool`

GetRecording returns the Recording field if non-nil, zero value otherwise.

### GetRecordingOk

`func (o *VoiceCallResponseResults) GetRecordingOk() (*bool, bool)`

GetRecordingOk returns a tuple with the Recording field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecording

`func (o *VoiceCallResponseResults) SetRecording(v bool)`

SetRecording sets Recording field to given value.

### HasRecording

`func (o *VoiceCallResponseResults) HasRecording() bool`

HasRecording returns a boolean if a field has been set.

### GetRecordingReady

`func (o *VoiceCallResponseResults) GetRecordingReady() bool`

GetRecordingReady returns the RecordingReady field if non-nil, zero value otherwise.

### GetRecordingReadyOk

`func (o *VoiceCallResponseResults) GetRecordingReadyOk() (*bool, bool)`

GetRecordingReadyOk returns a tuple with the RecordingReady field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordingReady

`func (o *VoiceCallResponseResults) SetRecordingReady(v bool)`

SetRecordingReady sets RecordingReady field to given value.

### HasRecordingReady

`func (o *VoiceCallResponseResults) HasRecordingReady() bool`

HasRecordingReady returns a boolean if a field has been set.

### GetDirection

`func (o *VoiceCallResponseResults) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *VoiceCallResponseResults) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *VoiceCallResponseResults) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *VoiceCallResponseResults) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetState

`func (o *VoiceCallResponseResults) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *VoiceCallResponseResults) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *VoiceCallResponseResults) SetState(v string)`

SetState sets State field to given value.


### GetReceivedFrames

`func (o *VoiceCallResponseResults) GetReceivedFrames() int32`

GetReceivedFrames returns the ReceivedFrames field if non-nil, zero value otherwise.

### GetReceivedFramesOk

`func (o *VoiceCallResponseResults) GetReceivedFramesOk() (*int32, bool)`

GetReceivedFramesOk returns a tuple with the ReceivedFrames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedFrames

`func (o *VoiceCallResponseResults) SetReceivedFrames(v int32)`

SetReceivedFrames sets ReceivedFrames field to given value.


### GetReceivedVideoFrames

`func (o *VoiceCallResponseResults) GetReceivedVideoFrames() int32`

GetReceivedVideoFrames returns the ReceivedVideoFrames field if non-nil, zero value otherwise.

### GetReceivedVideoFramesOk

`func (o *VoiceCallResponseResults) GetReceivedVideoFramesOk() (*int32, bool)`

GetReceivedVideoFramesOk returns a tuple with the ReceivedVideoFrames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedVideoFrames

`func (o *VoiceCallResponseResults) SetReceivedVideoFrames(v int32)`

SetReceivedVideoFrames sets ReceivedVideoFrames field to given value.

### HasReceivedVideoFrames

`func (o *VoiceCallResponseResults) HasReceivedVideoFrames() bool`

HasReceivedVideoFrames returns a boolean if a field has been set.

### GetAudioDetected

`func (o *VoiceCallResponseResults) GetAudioDetected() bool`

GetAudioDetected returns the AudioDetected field if non-nil, zero value otherwise.

### GetAudioDetectedOk

`func (o *VoiceCallResponseResults) GetAudioDetectedOk() (*bool, bool)`

GetAudioDetectedOk returns a tuple with the AudioDetected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioDetected

`func (o *VoiceCallResponseResults) SetAudioDetected(v bool)`

SetAudioDetected sets AudioDetected field to given value.


### GetDetails

`func (o *VoiceCallResponseResults) GetDetails() VoiceCallDetails`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *VoiceCallResponseResults) GetDetailsOk() (*VoiceCallDetails, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *VoiceCallResponseResults) SetDetails(v VoiceCallDetails)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *VoiceCallResponseResults) HasDetails() bool`

HasDetails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


