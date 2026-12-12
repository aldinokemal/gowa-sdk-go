# DeviceProxySettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** |  | [optional] 
**ProxyUrl** | Pointer to **string** | The device&#39;s own proxy with credentials masked; empty when it uses the global proxy. | [optional] 
**EffectiveProxyUrl** | Pointer to **string** | What the connection uses, the device proxy, else WHATSAPP_PROXY, else empty (direct). Credentials masked. | [optional] 
**Reconnected** | Pointer to **bool** | True when a connected device was reconnected to apply a change. | [optional] 

## Methods

### NewDeviceProxySettings

`func NewDeviceProxySettings() *DeviceProxySettings`

NewDeviceProxySettings instantiates a new DeviceProxySettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceProxySettingsWithDefaults

`func NewDeviceProxySettingsWithDefaults() *DeviceProxySettings`

NewDeviceProxySettingsWithDefaults instantiates a new DeviceProxySettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *DeviceProxySettings) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *DeviceProxySettings) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *DeviceProxySettings) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *DeviceProxySettings) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetProxyUrl

`func (o *DeviceProxySettings) GetProxyUrl() string`

GetProxyUrl returns the ProxyUrl field if non-nil, zero value otherwise.

### GetProxyUrlOk

`func (o *DeviceProxySettings) GetProxyUrlOk() (*string, bool)`

GetProxyUrlOk returns a tuple with the ProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyUrl

`func (o *DeviceProxySettings) SetProxyUrl(v string)`

SetProxyUrl sets ProxyUrl field to given value.

### HasProxyUrl

`func (o *DeviceProxySettings) HasProxyUrl() bool`

HasProxyUrl returns a boolean if a field has been set.

### GetEffectiveProxyUrl

`func (o *DeviceProxySettings) GetEffectiveProxyUrl() string`

GetEffectiveProxyUrl returns the EffectiveProxyUrl field if non-nil, zero value otherwise.

### GetEffectiveProxyUrlOk

`func (o *DeviceProxySettings) GetEffectiveProxyUrlOk() (*string, bool)`

GetEffectiveProxyUrlOk returns a tuple with the EffectiveProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveProxyUrl

`func (o *DeviceProxySettings) SetEffectiveProxyUrl(v string)`

SetEffectiveProxyUrl sets EffectiveProxyUrl field to given value.

### HasEffectiveProxyUrl

`func (o *DeviceProxySettings) HasEffectiveProxyUrl() bool`

HasEffectiveProxyUrl returns a boolean if a field has been set.

### GetReconnected

`func (o *DeviceProxySettings) GetReconnected() bool`

GetReconnected returns the Reconnected field if non-nil, zero value otherwise.

### GetReconnectedOk

`func (o *DeviceProxySettings) GetReconnectedOk() (*bool, bool)`

GetReconnectedOk returns a tuple with the Reconnected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReconnected

`func (o *DeviceProxySettings) SetReconnected(v bool)`

SetReconnected sets Reconnected field to given value.

### HasReconnected

`func (o *DeviceProxySettings) HasReconnected() bool`

HasReconnected returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


