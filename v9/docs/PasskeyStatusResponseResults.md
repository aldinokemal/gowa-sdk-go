# PasskeyStatusResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Challenge** | Pointer to [**NullablePasskeyStatusResponseResultsChallenge**](PasskeyStatusResponseResultsChallenge.md) |  | [optional] 
**Code** | Pointer to **string** | Pairing confirmation code (set while awaiting confirmation) | [optional] 
**SkipHandoffUx** | Pointer to **bool** |  | [optional] 

## Methods

### NewPasskeyStatusResponseResults

`func NewPasskeyStatusResponseResults() *PasskeyStatusResponseResults`

NewPasskeyStatusResponseResults instantiates a new PasskeyStatusResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPasskeyStatusResponseResultsWithDefaults

`func NewPasskeyStatusResponseResultsWithDefaults() *PasskeyStatusResponseResults`

NewPasskeyStatusResponseResultsWithDefaults instantiates a new PasskeyStatusResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *PasskeyStatusResponseResults) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *PasskeyStatusResponseResults) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *PasskeyStatusResponseResults) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *PasskeyStatusResponseResults) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetStatus

`func (o *PasskeyStatusResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PasskeyStatusResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PasskeyStatusResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PasskeyStatusResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetChallenge

`func (o *PasskeyStatusResponseResults) GetChallenge() PasskeyStatusResponseResultsChallenge`

GetChallenge returns the Challenge field if non-nil, zero value otherwise.

### GetChallengeOk

`func (o *PasskeyStatusResponseResults) GetChallengeOk() (*PasskeyStatusResponseResultsChallenge, bool)`

GetChallengeOk returns a tuple with the Challenge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChallenge

`func (o *PasskeyStatusResponseResults) SetChallenge(v PasskeyStatusResponseResultsChallenge)`

SetChallenge sets Challenge field to given value.

### HasChallenge

`func (o *PasskeyStatusResponseResults) HasChallenge() bool`

HasChallenge returns a boolean if a field has been set.

### SetChallengeNil

`func (o *PasskeyStatusResponseResults) SetChallengeNil(b bool)`

 SetChallengeNil sets the value for Challenge to be an explicit nil

### UnsetChallenge
`func (o *PasskeyStatusResponseResults) UnsetChallenge()`

UnsetChallenge ensures that no value is present for Challenge, not even an explicit nil
### GetCode

`func (o *PasskeyStatusResponseResults) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *PasskeyStatusResponseResults) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *PasskeyStatusResponseResults) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *PasskeyStatusResponseResults) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetSkipHandoffUx

`func (o *PasskeyStatusResponseResults) GetSkipHandoffUx() bool`

GetSkipHandoffUx returns the SkipHandoffUx field if non-nil, zero value otherwise.

### GetSkipHandoffUxOk

`func (o *PasskeyStatusResponseResults) GetSkipHandoffUxOk() (*bool, bool)`

GetSkipHandoffUxOk returns a tuple with the SkipHandoffUx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipHandoffUx

`func (o *PasskeyStatusResponseResults) SetSkipHandoffUx(v bool)`

SetSkipHandoffUx sets SkipHandoffUx field to given value.

### HasSkipHandoffUx

`func (o *PasskeyStatusResponseResults) HasSkipHandoffUx() bool`

HasSkipHandoffUx returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


