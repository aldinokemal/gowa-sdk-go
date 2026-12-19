# LabelListResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]Label**](Label.md) |  | 
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 

## Methods

### NewLabelListResponseResults

`func NewLabelListResponseResults(data []Label, pagination OffsetPagination, ) *LabelListResponseResults`

NewLabelListResponseResults instantiates a new LabelListResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLabelListResponseResultsWithDefaults

`func NewLabelListResponseResultsWithDefaults() *LabelListResponseResults`

NewLabelListResponseResultsWithDefaults instantiates a new LabelListResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *LabelListResponseResults) GetData() []Label`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *LabelListResponseResults) GetDataOk() (*[]Label, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *LabelListResponseResults) SetData(v []Label)`

SetData sets Data field to given value.


### GetPagination

`func (o *LabelListResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *LabelListResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *LabelListResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


