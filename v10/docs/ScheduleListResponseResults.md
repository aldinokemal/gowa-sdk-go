# ScheduleListResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Schedule**](Schedule.md) |  | 
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 

## Methods

### NewScheduleListResponseResults

`func NewScheduleListResponseResults(data []Schedule, pagination OffsetPagination, ) *ScheduleListResponseResults`

NewScheduleListResponseResults instantiates a new ScheduleListResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleListResponseResultsWithDefaults

`func NewScheduleListResponseResultsWithDefaults() *ScheduleListResponseResults`

NewScheduleListResponseResultsWithDefaults instantiates a new ScheduleListResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ScheduleListResponseResults) GetData() []Schedule`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ScheduleListResponseResults) GetDataOk() (*[]Schedule, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ScheduleListResponseResults) SetData(v []Schedule)`

SetData sets Data field to given value.


### GetPagination

`func (o *ScheduleListResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *ScheduleListResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *ScheduleListResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


