# BlastListResponseAllOfResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]BlastSummary**](BlastSummary.md) |  | 
**Pagination** | [**BlastPagination**](BlastPagination.md) |  | 

## Methods

### NewBlastListResponseAllOfResults

`func NewBlastListResponseAllOfResults(data []BlastSummary, pagination BlastPagination, ) *BlastListResponseAllOfResults`

NewBlastListResponseAllOfResults instantiates a new BlastListResponseAllOfResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastListResponseAllOfResultsWithDefaults

`func NewBlastListResponseAllOfResultsWithDefaults() *BlastListResponseAllOfResults`

NewBlastListResponseAllOfResultsWithDefaults instantiates a new BlastListResponseAllOfResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *BlastListResponseAllOfResults) GetData() []BlastSummary`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *BlastListResponseAllOfResults) GetDataOk() (*[]BlastSummary, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *BlastListResponseAllOfResults) SetData(v []BlastSummary)`

SetData sets Data field to given value.


### GetPagination

`func (o *BlastListResponseAllOfResults) GetPagination() BlastPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *BlastListResponseAllOfResults) GetPaginationOk() (*BlastPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *BlastListResponseAllOfResults) SetPagination(v BlastPagination)`

SetPagination sets Pagination field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


