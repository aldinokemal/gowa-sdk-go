# AppMetrics200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **string** |  | [optional] 
**SessionStore** | Pointer to **string** |  | [optional] 
**Devices** | Pointer to [**AppMetrics200ResponseResultsDevices**](AppMetrics200ResponseResultsDevices.md) |  | [optional] 
**System** | Pointer to [**AppMetrics200ResponseResultsSystem**](AppMetrics200ResponseResultsSystem.md) |  | [optional] 

## Methods

### NewAppMetrics200ResponseResults

`func NewAppMetrics200ResponseResults() *AppMetrics200ResponseResults`

NewAppMetrics200ResponseResults instantiates a new AppMetrics200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppMetrics200ResponseResultsWithDefaults

`func NewAppMetrics200ResponseResultsWithDefaults() *AppMetrics200ResponseResults`

NewAppMetrics200ResponseResultsWithDefaults instantiates a new AppMetrics200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *AppMetrics200ResponseResults) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *AppMetrics200ResponseResults) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *AppMetrics200ResponseResults) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *AppMetrics200ResponseResults) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetSessionStore

`func (o *AppMetrics200ResponseResults) GetSessionStore() string`

GetSessionStore returns the SessionStore field if non-nil, zero value otherwise.

### GetSessionStoreOk

`func (o *AppMetrics200ResponseResults) GetSessionStoreOk() (*string, bool)`

GetSessionStoreOk returns a tuple with the SessionStore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionStore

`func (o *AppMetrics200ResponseResults) SetSessionStore(v string)`

SetSessionStore sets SessionStore field to given value.

### HasSessionStore

`func (o *AppMetrics200ResponseResults) HasSessionStore() bool`

HasSessionStore returns a boolean if a field has been set.

### GetDevices

`func (o *AppMetrics200ResponseResults) GetDevices() AppMetrics200ResponseResultsDevices`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *AppMetrics200ResponseResults) GetDevicesOk() (*AppMetrics200ResponseResultsDevices, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *AppMetrics200ResponseResults) SetDevices(v AppMetrics200ResponseResultsDevices)`

SetDevices sets Devices field to given value.

### HasDevices

`func (o *AppMetrics200ResponseResults) HasDevices() bool`

HasDevices returns a boolean if a field has been set.

### GetSystem

`func (o *AppMetrics200ResponseResults) GetSystem() AppMetrics200ResponseResultsSystem`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *AppMetrics200ResponseResults) GetSystemOk() (*AppMetrics200ResponseResultsSystem, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *AppMetrics200ResponseResults) SetSystem(v AppMetrics200ResponseResultsSystem)`

SetSystem sets System field to given value.

### HasSystem

`func (o *AppMetrics200ResponseResults) HasSystem() bool`

HasSystem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


