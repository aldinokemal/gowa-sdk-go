# AppMetrics200ResponseResultsSystem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartedAt** | Pointer to **time.Time** |  | [optional] 
**UptimeSeconds** | Pointer to **int32** |  | [optional] 
**GoVersion** | Pointer to **string** |  | [optional] 
**CpuSeconds** | Pointer to **NullableFloat32** |  | [optional] 
**Memory** | Pointer to [**AppMetrics200ResponseResultsSystemMemory**](AppMetrics200ResponseResultsSystemMemory.md) |  | [optional] 
**Folders** | Pointer to [**map[string]AppMetrics200ResponseResultsSystemFoldersValue**](AppMetrics200ResponseResultsSystemFoldersValue.md) |  | [optional] 
**Filesystem** | Pointer to [**AppMetrics200ResponseResultsSystemFilesystem**](AppMetrics200ResponseResultsSystemFilesystem.md) |  | [optional] 

## Methods

### NewAppMetrics200ResponseResultsSystem

`func NewAppMetrics200ResponseResultsSystem() *AppMetrics200ResponseResultsSystem`

NewAppMetrics200ResponseResultsSystem instantiates a new AppMetrics200ResponseResultsSystem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppMetrics200ResponseResultsSystemWithDefaults

`func NewAppMetrics200ResponseResultsSystemWithDefaults() *AppMetrics200ResponseResultsSystem`

NewAppMetrics200ResponseResultsSystemWithDefaults instantiates a new AppMetrics200ResponseResultsSystem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartedAt

`func (o *AppMetrics200ResponseResultsSystem) GetStartedAt() time.Time`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *AppMetrics200ResponseResultsSystem) GetStartedAtOk() (*time.Time, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *AppMetrics200ResponseResultsSystem) SetStartedAt(v time.Time)`

SetStartedAt sets StartedAt field to given value.

### HasStartedAt

`func (o *AppMetrics200ResponseResultsSystem) HasStartedAt() bool`

HasStartedAt returns a boolean if a field has been set.

### GetUptimeSeconds

`func (o *AppMetrics200ResponseResultsSystem) GetUptimeSeconds() int32`

GetUptimeSeconds returns the UptimeSeconds field if non-nil, zero value otherwise.

### GetUptimeSecondsOk

`func (o *AppMetrics200ResponseResultsSystem) GetUptimeSecondsOk() (*int32, bool)`

GetUptimeSecondsOk returns a tuple with the UptimeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeSeconds

`func (o *AppMetrics200ResponseResultsSystem) SetUptimeSeconds(v int32)`

SetUptimeSeconds sets UptimeSeconds field to given value.

### HasUptimeSeconds

`func (o *AppMetrics200ResponseResultsSystem) HasUptimeSeconds() bool`

HasUptimeSeconds returns a boolean if a field has been set.

### GetGoVersion

`func (o *AppMetrics200ResponseResultsSystem) GetGoVersion() string`

GetGoVersion returns the GoVersion field if non-nil, zero value otherwise.

### GetGoVersionOk

`func (o *AppMetrics200ResponseResultsSystem) GetGoVersionOk() (*string, bool)`

GetGoVersionOk returns a tuple with the GoVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoVersion

`func (o *AppMetrics200ResponseResultsSystem) SetGoVersion(v string)`

SetGoVersion sets GoVersion field to given value.

### HasGoVersion

`func (o *AppMetrics200ResponseResultsSystem) HasGoVersion() bool`

HasGoVersion returns a boolean if a field has been set.

### GetCpuSeconds

`func (o *AppMetrics200ResponseResultsSystem) GetCpuSeconds() float32`

GetCpuSeconds returns the CpuSeconds field if non-nil, zero value otherwise.

### GetCpuSecondsOk

`func (o *AppMetrics200ResponseResultsSystem) GetCpuSecondsOk() (*float32, bool)`

GetCpuSecondsOk returns a tuple with the CpuSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuSeconds

`func (o *AppMetrics200ResponseResultsSystem) SetCpuSeconds(v float32)`

SetCpuSeconds sets CpuSeconds field to given value.

### HasCpuSeconds

`func (o *AppMetrics200ResponseResultsSystem) HasCpuSeconds() bool`

HasCpuSeconds returns a boolean if a field has been set.

### SetCpuSecondsNil

`func (o *AppMetrics200ResponseResultsSystem) SetCpuSecondsNil(b bool)`

 SetCpuSecondsNil sets the value for CpuSeconds to be an explicit nil

### UnsetCpuSeconds
`func (o *AppMetrics200ResponseResultsSystem) UnsetCpuSeconds()`

UnsetCpuSeconds ensures that no value is present for CpuSeconds, not even an explicit nil
### GetMemory

`func (o *AppMetrics200ResponseResultsSystem) GetMemory() AppMetrics200ResponseResultsSystemMemory`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *AppMetrics200ResponseResultsSystem) GetMemoryOk() (*AppMetrics200ResponseResultsSystemMemory, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *AppMetrics200ResponseResultsSystem) SetMemory(v AppMetrics200ResponseResultsSystemMemory)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *AppMetrics200ResponseResultsSystem) HasMemory() bool`

HasMemory returns a boolean if a field has been set.

### GetFolders

`func (o *AppMetrics200ResponseResultsSystem) GetFolders() map[string]AppMetrics200ResponseResultsSystemFoldersValue`

GetFolders returns the Folders field if non-nil, zero value otherwise.

### GetFoldersOk

`func (o *AppMetrics200ResponseResultsSystem) GetFoldersOk() (*map[string]AppMetrics200ResponseResultsSystemFoldersValue, bool)`

GetFoldersOk returns a tuple with the Folders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolders

`func (o *AppMetrics200ResponseResultsSystem) SetFolders(v map[string]AppMetrics200ResponseResultsSystemFoldersValue)`

SetFolders sets Folders field to given value.

### HasFolders

`func (o *AppMetrics200ResponseResultsSystem) HasFolders() bool`

HasFolders returns a boolean if a field has been set.

### GetFilesystem

`func (o *AppMetrics200ResponseResultsSystem) GetFilesystem() AppMetrics200ResponseResultsSystemFilesystem`

GetFilesystem returns the Filesystem field if non-nil, zero value otherwise.

### GetFilesystemOk

`func (o *AppMetrics200ResponseResultsSystem) GetFilesystemOk() (*AppMetrics200ResponseResultsSystemFilesystem, bool)`

GetFilesystemOk returns a tuple with the Filesystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilesystem

`func (o *AppMetrics200ResponseResultsSystem) SetFilesystem(v AppMetrics200ResponseResultsSystemFilesystem)`

SetFilesystem sets Filesystem field to given value.

### HasFilesystem

`func (o *AppMetrics200ResponseResultsSystem) HasFilesystem() bool`

HasFilesystem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


