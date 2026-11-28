# DeviceLoginWithCodeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **int32** |  | [optional] 
**Results** | Pointer to [**DeviceLoginWithCodeResponseResults**](DeviceLoginWithCodeResponseResults.md) |  | [optional] 

## Methods

### NewDeviceLoginWithCodeResponse

`func NewDeviceLoginWithCodeResponse() *DeviceLoginWithCodeResponse`

NewDeviceLoginWithCodeResponse instantiates a new DeviceLoginWithCodeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceLoginWithCodeResponseWithDefaults

`func NewDeviceLoginWithCodeResponseWithDefaults() *DeviceLoginWithCodeResponse`

NewDeviceLoginWithCodeResponseWithDefaults instantiates a new DeviceLoginWithCodeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *DeviceLoginWithCodeResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *DeviceLoginWithCodeResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *DeviceLoginWithCodeResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *DeviceLoginWithCodeResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *DeviceLoginWithCodeResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DeviceLoginWithCodeResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DeviceLoginWithCodeResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DeviceLoginWithCodeResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetStatus

`func (o *DeviceLoginWithCodeResponse) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DeviceLoginWithCodeResponse) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DeviceLoginWithCodeResponse) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DeviceLoginWithCodeResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetResults

`func (o *DeviceLoginWithCodeResponse) GetResults() DeviceLoginWithCodeResponseResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *DeviceLoginWithCodeResponse) GetResultsOk() (*DeviceLoginWithCodeResponseResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *DeviceLoginWithCodeResponse) SetResults(v DeviceLoginWithCodeResponseResults)`

SetResults sets Results field to given value.

### HasResults

`func (o *DeviceLoginWithCodeResponse) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


