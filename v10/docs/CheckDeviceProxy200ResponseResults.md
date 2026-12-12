# CheckDeviceProxy200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProxyUrl** | Pointer to **string** | Tested proxy with credentials masked; empty for a direct connection | [optional] 
**Reachable** | Pointer to **bool** |  | [optional] 
**StatusCode** | Pointer to **int32** | HTTP status WhatsApp Web answered with | [optional] 
**LatencyMs** | Pointer to **int64** |  | [optional] 
**Error** | Pointer to **string** | Why the check failed, one of: host not found, timed out, connection refused, proxy refused the credentials, TLS handshake failed, connection failed | [optional] 

## Methods

### NewCheckDeviceProxy200ResponseResults

`func NewCheckDeviceProxy200ResponseResults() *CheckDeviceProxy200ResponseResults`

NewCheckDeviceProxy200ResponseResults instantiates a new CheckDeviceProxy200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCheckDeviceProxy200ResponseResultsWithDefaults

`func NewCheckDeviceProxy200ResponseResultsWithDefaults() *CheckDeviceProxy200ResponseResults`

NewCheckDeviceProxy200ResponseResultsWithDefaults instantiates a new CheckDeviceProxy200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProxyUrl

`func (o *CheckDeviceProxy200ResponseResults) GetProxyUrl() string`

GetProxyUrl returns the ProxyUrl field if non-nil, zero value otherwise.

### GetProxyUrlOk

`func (o *CheckDeviceProxy200ResponseResults) GetProxyUrlOk() (*string, bool)`

GetProxyUrlOk returns a tuple with the ProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyUrl

`func (o *CheckDeviceProxy200ResponseResults) SetProxyUrl(v string)`

SetProxyUrl sets ProxyUrl field to given value.

### HasProxyUrl

`func (o *CheckDeviceProxy200ResponseResults) HasProxyUrl() bool`

HasProxyUrl returns a boolean if a field has been set.

### GetReachable

`func (o *CheckDeviceProxy200ResponseResults) GetReachable() bool`

GetReachable returns the Reachable field if non-nil, zero value otherwise.

### GetReachableOk

`func (o *CheckDeviceProxy200ResponseResults) GetReachableOk() (*bool, bool)`

GetReachableOk returns a tuple with the Reachable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReachable

`func (o *CheckDeviceProxy200ResponseResults) SetReachable(v bool)`

SetReachable sets Reachable field to given value.

### HasReachable

`func (o *CheckDeviceProxy200ResponseResults) HasReachable() bool`

HasReachable returns a boolean if a field has been set.

### GetStatusCode

`func (o *CheckDeviceProxy200ResponseResults) GetStatusCode() int32`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *CheckDeviceProxy200ResponseResults) GetStatusCodeOk() (*int32, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *CheckDeviceProxy200ResponseResults) SetStatusCode(v int32)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *CheckDeviceProxy200ResponseResults) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.

### GetLatencyMs

`func (o *CheckDeviceProxy200ResponseResults) GetLatencyMs() int64`

GetLatencyMs returns the LatencyMs field if non-nil, zero value otherwise.

### GetLatencyMsOk

`func (o *CheckDeviceProxy200ResponseResults) GetLatencyMsOk() (*int64, bool)`

GetLatencyMsOk returns a tuple with the LatencyMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatencyMs

`func (o *CheckDeviceProxy200ResponseResults) SetLatencyMs(v int64)`

SetLatencyMs sets LatencyMs field to given value.

### HasLatencyMs

`func (o *CheckDeviceProxy200ResponseResults) HasLatencyMs() bool`

HasLatencyMs returns a boolean if a field has been set.

### GetError

`func (o *CheckDeviceProxy200ResponseResults) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CheckDeviceProxy200ResponseResults) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CheckDeviceProxy200ResponseResults) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *CheckDeviceProxy200ResponseResults) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


