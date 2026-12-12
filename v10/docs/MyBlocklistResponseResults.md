# MyBlocklistResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]BlocklistItem**](BlocklistItem.md) |  | 
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 

## Methods

### NewMyBlocklistResponseResults

`func NewMyBlocklistResponseResults(data []BlocklistItem, pagination OffsetPagination, ) *MyBlocklistResponseResults`

NewMyBlocklistResponseResults instantiates a new MyBlocklistResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyBlocklistResponseResultsWithDefaults

`func NewMyBlocklistResponseResultsWithDefaults() *MyBlocklistResponseResults`

NewMyBlocklistResponseResultsWithDefaults instantiates a new MyBlocklistResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MyBlocklistResponseResults) GetData() []BlocklistItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MyBlocklistResponseResults) GetDataOk() (*[]BlocklistItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MyBlocklistResponseResults) SetData(v []BlocklistItem)`

SetData sets Data field to given value.


### GetPagination

`func (o *MyBlocklistResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *MyBlocklistResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *MyBlocklistResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


