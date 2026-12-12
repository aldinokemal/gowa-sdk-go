# SetDeviceProxyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProxyUrl** | **string** | socks5, http or https proxy URL; empty string to use WHATSAPP_PROXY. | 

## Methods

### NewSetDeviceProxyRequest

`func NewSetDeviceProxyRequest(proxyUrl string, ) *SetDeviceProxyRequest`

NewSetDeviceProxyRequest instantiates a new SetDeviceProxyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetDeviceProxyRequestWithDefaults

`func NewSetDeviceProxyRequestWithDefaults() *SetDeviceProxyRequest`

NewSetDeviceProxyRequestWithDefaults instantiates a new SetDeviceProxyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProxyUrl

`func (o *SetDeviceProxyRequest) GetProxyUrl() string`

GetProxyUrl returns the ProxyUrl field if non-nil, zero value otherwise.

### GetProxyUrlOk

`func (o *SetDeviceProxyRequest) GetProxyUrlOk() (*string, bool)`

GetProxyUrlOk returns a tuple with the ProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyUrl

`func (o *SetDeviceProxyRequest) SetProxyUrl(v string)`

SetProxyUrl sets ProxyUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


