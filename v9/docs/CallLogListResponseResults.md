# CallLogListResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]CallLog**](CallLog.md) |  | [optional] 
**Pagination** | Pointer to [**CallLogListResponseResultsPagination**](CallLogListResponseResultsPagination.md) |  | [optional] 

## Methods

### NewCallLogListResponseResults

`func NewCallLogListResponseResults() *CallLogListResponseResults`

NewCallLogListResponseResults instantiates a new CallLogListResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallLogListResponseResultsWithDefaults

`func NewCallLogListResponseResultsWithDefaults() *CallLogListResponseResults`

NewCallLogListResponseResultsWithDefaults instantiates a new CallLogListResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CallLogListResponseResults) GetData() []CallLog`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CallLogListResponseResults) GetDataOk() (*[]CallLog, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CallLogListResponseResults) SetData(v []CallLog)`

SetData sets Data field to given value.

### HasData

`func (o *CallLogListResponseResults) HasData() bool`

HasData returns a boolean if a field has been set.

### GetPagination

`func (o *CallLogListResponseResults) GetPagination() CallLogListResponseResultsPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *CallLogListResponseResults) GetPaginationOk() (*CallLogListResponseResultsPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *CallLogListResponseResults) SetPagination(v CallLogListResponseResultsPagination)`

SetPagination sets Pagination field to given value.

### HasPagination

`func (o *CallLogListResponseResults) HasPagination() bool`

HasPagination returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


