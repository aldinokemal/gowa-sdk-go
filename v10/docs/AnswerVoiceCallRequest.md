# AnswerVoiceCallRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallId** | **string** |  | 
**TestTone** | Pointer to **bool** | Play two short beeps after acceptance. Mutually exclusive with browser_audio and media_control. | [optional] [default to false]
**BrowserAudio** | Pointer to **bool** | Request a one-use audio_token and attach the browser within 15 seconds. Mutually exclusive with test_tone. | [optional] [default to false]
**Video** | Pointer to **bool** | Request experimental browser video and a separate one-use video_token. Requires video_calls, browser_audio&#x3D;true and test_tone&#x3D;false. Must match the offer when answering. | [optional] [default to false]
**MediaControl** | Pointer to **bool** | Request a private media_token for playback and recording. May be used with browser_audio. | [optional] [default to false]

## Methods

### NewAnswerVoiceCallRequest

`func NewAnswerVoiceCallRequest(callId string, ) *AnswerVoiceCallRequest`

NewAnswerVoiceCallRequest instantiates a new AnswerVoiceCallRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnswerVoiceCallRequestWithDefaults

`func NewAnswerVoiceCallRequestWithDefaults() *AnswerVoiceCallRequest`

NewAnswerVoiceCallRequestWithDefaults instantiates a new AnswerVoiceCallRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallId

`func (o *AnswerVoiceCallRequest) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *AnswerVoiceCallRequest) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *AnswerVoiceCallRequest) SetCallId(v string)`

SetCallId sets CallId field to given value.


### GetTestTone

`func (o *AnswerVoiceCallRequest) GetTestTone() bool`

GetTestTone returns the TestTone field if non-nil, zero value otherwise.

### GetTestToneOk

`func (o *AnswerVoiceCallRequest) GetTestToneOk() (*bool, bool)`

GetTestToneOk returns a tuple with the TestTone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTone

`func (o *AnswerVoiceCallRequest) SetTestTone(v bool)`

SetTestTone sets TestTone field to given value.

### HasTestTone

`func (o *AnswerVoiceCallRequest) HasTestTone() bool`

HasTestTone returns a boolean if a field has been set.

### GetBrowserAudio

`func (o *AnswerVoiceCallRequest) GetBrowserAudio() bool`

GetBrowserAudio returns the BrowserAudio field if non-nil, zero value otherwise.

### GetBrowserAudioOk

`func (o *AnswerVoiceCallRequest) GetBrowserAudioOk() (*bool, bool)`

GetBrowserAudioOk returns a tuple with the BrowserAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserAudio

`func (o *AnswerVoiceCallRequest) SetBrowserAudio(v bool)`

SetBrowserAudio sets BrowserAudio field to given value.

### HasBrowserAudio

`func (o *AnswerVoiceCallRequest) HasBrowserAudio() bool`

HasBrowserAudio returns a boolean if a field has been set.

### GetVideo

`func (o *AnswerVoiceCallRequest) GetVideo() bool`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *AnswerVoiceCallRequest) GetVideoOk() (*bool, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *AnswerVoiceCallRequest) SetVideo(v bool)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *AnswerVoiceCallRequest) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetMediaControl

`func (o *AnswerVoiceCallRequest) GetMediaControl() bool`

GetMediaControl returns the MediaControl field if non-nil, zero value otherwise.

### GetMediaControlOk

`func (o *AnswerVoiceCallRequest) GetMediaControlOk() (*bool, bool)`

GetMediaControlOk returns a tuple with the MediaControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaControl

`func (o *AnswerVoiceCallRequest) SetMediaControl(v bool)`

SetMediaControl sets MediaControl field to given value.

### HasMediaControl

`func (o *AnswerVoiceCallRequest) HasMediaControl() bool`

HasMediaControl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


