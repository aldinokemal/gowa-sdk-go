# StartVoiceCallRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Target** | **string** | International phone number, phone JID or LID for one person | 
**TestTone** | Pointer to **bool** | Play two short beeps after acceptance. Mutually exclusive with browser_audio and media_control. | [optional] [default to false]
**BrowserAudio** | Pointer to **bool** | Request a one-use audio_token and attach the browser within 15 seconds. Mutually exclusive with test_tone. | [optional] [default to false]
**Video** | Pointer to **bool** | Request experimental browser video and a separate one-use video_token. Requires video_calls, browser_audio&#x3D;true and test_tone&#x3D;false. Must match the offer when answering. | [optional] [default to false]
**MediaControl** | Pointer to **bool** | Request a private media_token for playback and recording. May be used with browser_audio. | [optional] [default to false]

## Methods

### NewStartVoiceCallRequest

`func NewStartVoiceCallRequest(target string, ) *StartVoiceCallRequest`

NewStartVoiceCallRequest instantiates a new StartVoiceCallRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStartVoiceCallRequestWithDefaults

`func NewStartVoiceCallRequestWithDefaults() *StartVoiceCallRequest`

NewStartVoiceCallRequestWithDefaults instantiates a new StartVoiceCallRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTarget

`func (o *StartVoiceCallRequest) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *StartVoiceCallRequest) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *StartVoiceCallRequest) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetTestTone

`func (o *StartVoiceCallRequest) GetTestTone() bool`

GetTestTone returns the TestTone field if non-nil, zero value otherwise.

### GetTestToneOk

`func (o *StartVoiceCallRequest) GetTestToneOk() (*bool, bool)`

GetTestToneOk returns a tuple with the TestTone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTone

`func (o *StartVoiceCallRequest) SetTestTone(v bool)`

SetTestTone sets TestTone field to given value.

### HasTestTone

`func (o *StartVoiceCallRequest) HasTestTone() bool`

HasTestTone returns a boolean if a field has been set.

### GetBrowserAudio

`func (o *StartVoiceCallRequest) GetBrowserAudio() bool`

GetBrowserAudio returns the BrowserAudio field if non-nil, zero value otherwise.

### GetBrowserAudioOk

`func (o *StartVoiceCallRequest) GetBrowserAudioOk() (*bool, bool)`

GetBrowserAudioOk returns a tuple with the BrowserAudio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserAudio

`func (o *StartVoiceCallRequest) SetBrowserAudio(v bool)`

SetBrowserAudio sets BrowserAudio field to given value.

### HasBrowserAudio

`func (o *StartVoiceCallRequest) HasBrowserAudio() bool`

HasBrowserAudio returns a boolean if a field has been set.

### GetVideo

`func (o *StartVoiceCallRequest) GetVideo() bool`

GetVideo returns the Video field if non-nil, zero value otherwise.

### GetVideoOk

`func (o *StartVoiceCallRequest) GetVideoOk() (*bool, bool)`

GetVideoOk returns a tuple with the Video field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideo

`func (o *StartVoiceCallRequest) SetVideo(v bool)`

SetVideo sets Video field to given value.

### HasVideo

`func (o *StartVoiceCallRequest) HasVideo() bool`

HasVideo returns a boolean if a field has been set.

### GetMediaControl

`func (o *StartVoiceCallRequest) GetMediaControl() bool`

GetMediaControl returns the MediaControl field if non-nil, zero value otherwise.

### GetMediaControlOk

`func (o *StartVoiceCallRequest) GetMediaControlOk() (*bool, bool)`

GetMediaControlOk returns a tuple with the MediaControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaControl

`func (o *StartVoiceCallRequest) SetMediaControl(v bool)`

SetMediaControl sets MediaControl field to given value.

### HasMediaControl

`func (o *StartVoiceCallRequest) HasMediaControl() bool`

HasMediaControl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


