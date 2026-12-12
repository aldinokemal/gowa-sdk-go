# GetDeviceProxy200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**DeviceProxySettings**](DeviceProxySettings.md) |  | [optional] 

## Methods

### NewGetDeviceProxy200Response

`func NewGetDeviceProxy200Response() *GetDeviceProxy200Response`

NewGetDeviceProxy200Response instantiates a new GetDeviceProxy200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDeviceProxy200ResponseWithDefaults

`func NewGetDeviceProxy200ResponseWithDefaults() *GetDeviceProxy200Response`

NewGetDeviceProxy200ResponseWithDefaults instantiates a new GetDeviceProxy200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *GetDeviceProxy200Response) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetDeviceProxy200Response) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetDeviceProxy200Response) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetDeviceProxy200Response) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *GetDeviceProxy200Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetDeviceProxy200Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetDeviceProxy200Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *GetDeviceProxy200Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *GetDeviceProxy200Response) GetResults() DeviceProxySettings`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *GetDeviceProxy200Response) GetResultsOk() (*DeviceProxySettings, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *GetDeviceProxy200Response) SetResults(v DeviceProxySettings)`

SetResults sets Results field to given value.

### HasResults

`func (o *GetDeviceProxy200Response) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


