# AppMetrics200ResponseResultsSystemMemory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HeapAllocBytes** | Pointer to **int64** |  | [optional] 
**RuntimeSysBytes** | Pointer to **int64** |  | [optional] 
**ProcessRssBytes** | Pointer to **NullableInt64** |  | [optional] 
**ContainerBytes** | Pointer to **NullableInt64** |  | [optional] 
**ContainerLimitBytes** | Pointer to **NullableInt64** |  | [optional] 
**Goroutines** | Pointer to **int32** |  | [optional] 
**GcCycles** | Pointer to **int32** |  | [optional] 

## Methods

### NewAppMetrics200ResponseResultsSystemMemory

`func NewAppMetrics200ResponseResultsSystemMemory() *AppMetrics200ResponseResultsSystemMemory`

NewAppMetrics200ResponseResultsSystemMemory instantiates a new AppMetrics200ResponseResultsSystemMemory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppMetrics200ResponseResultsSystemMemoryWithDefaults

`func NewAppMetrics200ResponseResultsSystemMemoryWithDefaults() *AppMetrics200ResponseResultsSystemMemory`

NewAppMetrics200ResponseResultsSystemMemoryWithDefaults instantiates a new AppMetrics200ResponseResultsSystemMemory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeapAllocBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) GetHeapAllocBytes() int64`

GetHeapAllocBytes returns the HeapAllocBytes field if non-nil, zero value otherwise.

### GetHeapAllocBytesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetHeapAllocBytesOk() (*int64, bool)`

GetHeapAllocBytesOk returns a tuple with the HeapAllocBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeapAllocBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) SetHeapAllocBytes(v int64)`

SetHeapAllocBytes sets HeapAllocBytes field to given value.

### HasHeapAllocBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) HasHeapAllocBytes() bool`

HasHeapAllocBytes returns a boolean if a field has been set.

### GetRuntimeSysBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) GetRuntimeSysBytes() int64`

GetRuntimeSysBytes returns the RuntimeSysBytes field if non-nil, zero value otherwise.

### GetRuntimeSysBytesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetRuntimeSysBytesOk() (*int64, bool)`

GetRuntimeSysBytesOk returns a tuple with the RuntimeSysBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuntimeSysBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) SetRuntimeSysBytes(v int64)`

SetRuntimeSysBytes sets RuntimeSysBytes field to given value.

### HasRuntimeSysBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) HasRuntimeSysBytes() bool`

HasRuntimeSysBytes returns a boolean if a field has been set.

### GetProcessRssBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) GetProcessRssBytes() int64`

GetProcessRssBytes returns the ProcessRssBytes field if non-nil, zero value otherwise.

### GetProcessRssBytesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetProcessRssBytesOk() (*int64, bool)`

GetProcessRssBytesOk returns a tuple with the ProcessRssBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessRssBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) SetProcessRssBytes(v int64)`

SetProcessRssBytes sets ProcessRssBytes field to given value.

### HasProcessRssBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) HasProcessRssBytes() bool`

HasProcessRssBytes returns a boolean if a field has been set.

### SetProcessRssBytesNil

`func (o *AppMetrics200ResponseResultsSystemMemory) SetProcessRssBytesNil(b bool)`

 SetProcessRssBytesNil sets the value for ProcessRssBytes to be an explicit nil

### UnsetProcessRssBytes
`func (o *AppMetrics200ResponseResultsSystemMemory) UnsetProcessRssBytes()`

UnsetProcessRssBytes ensures that no value is present for ProcessRssBytes, not even an explicit nil
### GetContainerBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) GetContainerBytes() int64`

GetContainerBytes returns the ContainerBytes field if non-nil, zero value otherwise.

### GetContainerBytesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetContainerBytesOk() (*int64, bool)`

GetContainerBytesOk returns a tuple with the ContainerBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) SetContainerBytes(v int64)`

SetContainerBytes sets ContainerBytes field to given value.

### HasContainerBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) HasContainerBytes() bool`

HasContainerBytes returns a boolean if a field has been set.

### SetContainerBytesNil

`func (o *AppMetrics200ResponseResultsSystemMemory) SetContainerBytesNil(b bool)`

 SetContainerBytesNil sets the value for ContainerBytes to be an explicit nil

### UnsetContainerBytes
`func (o *AppMetrics200ResponseResultsSystemMemory) UnsetContainerBytes()`

UnsetContainerBytes ensures that no value is present for ContainerBytes, not even an explicit nil
### GetContainerLimitBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) GetContainerLimitBytes() int64`

GetContainerLimitBytes returns the ContainerLimitBytes field if non-nil, zero value otherwise.

### GetContainerLimitBytesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetContainerLimitBytesOk() (*int64, bool)`

GetContainerLimitBytesOk returns a tuple with the ContainerLimitBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerLimitBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) SetContainerLimitBytes(v int64)`

SetContainerLimitBytes sets ContainerLimitBytes field to given value.

### HasContainerLimitBytes

`func (o *AppMetrics200ResponseResultsSystemMemory) HasContainerLimitBytes() bool`

HasContainerLimitBytes returns a boolean if a field has been set.

### SetContainerLimitBytesNil

`func (o *AppMetrics200ResponseResultsSystemMemory) SetContainerLimitBytesNil(b bool)`

 SetContainerLimitBytesNil sets the value for ContainerLimitBytes to be an explicit nil

### UnsetContainerLimitBytes
`func (o *AppMetrics200ResponseResultsSystemMemory) UnsetContainerLimitBytes()`

UnsetContainerLimitBytes ensures that no value is present for ContainerLimitBytes, not even an explicit nil
### GetGoroutines

`func (o *AppMetrics200ResponseResultsSystemMemory) GetGoroutines() int32`

GetGoroutines returns the Goroutines field if non-nil, zero value otherwise.

### GetGoroutinesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetGoroutinesOk() (*int32, bool)`

GetGoroutinesOk returns a tuple with the Goroutines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoroutines

`func (o *AppMetrics200ResponseResultsSystemMemory) SetGoroutines(v int32)`

SetGoroutines sets Goroutines field to given value.

### HasGoroutines

`func (o *AppMetrics200ResponseResultsSystemMemory) HasGoroutines() bool`

HasGoroutines returns a boolean if a field has been set.

### GetGcCycles

`func (o *AppMetrics200ResponseResultsSystemMemory) GetGcCycles() int32`

GetGcCycles returns the GcCycles field if non-nil, zero value otherwise.

### GetGcCyclesOk

`func (o *AppMetrics200ResponseResultsSystemMemory) GetGcCyclesOk() (*int32, bool)`

GetGcCyclesOk returns a tuple with the GcCycles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcCycles

`func (o *AppMetrics200ResponseResultsSystemMemory) SetGcCycles(v int32)`

SetGcCycles sets GcCycles field to given value.

### HasGcCycles

`func (o *AppMetrics200ResponseResultsSystemMemory) HasGcCycles() bool`

HasGcCycles returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


