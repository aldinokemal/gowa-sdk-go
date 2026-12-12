# SetDeviceProxy200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**DeviceProxySettings**](DeviceProxySettings.md) |  | [optional] 

## Methods

### NewSetDeviceProxy200Response

`func NewSetDeviceProxy200Response() *SetDeviceProxy200Response`

NewSetDeviceProxy200Response instantiates a new SetDeviceProxy200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetDeviceProxy200ResponseWithDefaults

`func NewSetDeviceProxy200ResponseWithDefaults() *SetDeviceProxy200Response`

NewSetDeviceProxy200ResponseWithDefaults instantiates a new SetDeviceProxy200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *SetDeviceProxy200Response) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *SetDeviceProxy200Response) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *SetDeviceProxy200Response) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *SetDeviceProxy200Response) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *SetDeviceProxy200Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SetDeviceProxy200Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SetDeviceProxy200Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SetDeviceProxy200Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *SetDeviceProxy200Response) GetResults() DeviceProxySettings`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *SetDeviceProxy200Response) GetResultsOk() (*DeviceProxySettings, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *SetDeviceProxy200Response) SetResults(v DeviceProxySettings)`

SetResults sets Results field to given value.

### HasResults

`func (o *SetDeviceProxy200Response) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


