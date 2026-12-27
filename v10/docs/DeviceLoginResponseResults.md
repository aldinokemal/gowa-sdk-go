# DeviceLoginResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** |  | [optional] 
**QrLink** | Pointer to **string** | QR image URL under /statics. While any key is active, use the full signed URL with the same Authorization header. A Device API key needs whatsapp:session. Otherwise send Basic Auth when statics_require_auth is true. | [optional] 
**QrDuration** | Pointer to **int32** |  | [optional] 

## Methods

### NewDeviceLoginResponseResults

`func NewDeviceLoginResponseResults() *DeviceLoginResponseResults`

NewDeviceLoginResponseResults instantiates a new DeviceLoginResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceLoginResponseResultsWithDefaults

`func NewDeviceLoginResponseResultsWithDefaults() *DeviceLoginResponseResults`

NewDeviceLoginResponseResultsWithDefaults instantiates a new DeviceLoginResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *DeviceLoginResponseResults) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *DeviceLoginResponseResults) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *DeviceLoginResponseResults) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *DeviceLoginResponseResults) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetQrLink

`func (o *DeviceLoginResponseResults) GetQrLink() string`

GetQrLink returns the QrLink field if non-nil, zero value otherwise.

### GetQrLinkOk

`func (o *DeviceLoginResponseResults) GetQrLinkOk() (*string, bool)`

GetQrLinkOk returns a tuple with the QrLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQrLink

`func (o *DeviceLoginResponseResults) SetQrLink(v string)`

SetQrLink sets QrLink field to given value.

### HasQrLink

`func (o *DeviceLoginResponseResults) HasQrLink() bool`

HasQrLink returns a boolean if a field has been set.

### GetQrDuration

`func (o *DeviceLoginResponseResults) GetQrDuration() int32`

GetQrDuration returns the QrDuration field if non-nil, zero value otherwise.

### GetQrDurationOk

`func (o *DeviceLoginResponseResults) GetQrDurationOk() (*int32, bool)`

GetQrDurationOk returns a tuple with the QrDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQrDuration

`func (o *DeviceLoginResponseResults) SetQrDuration(v int32)`

SetQrDuration sets QrDuration field to given value.

### HasQrDuration

`func (o *DeviceLoginResponseResults) HasQrDuration() bool`

HasQrDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


