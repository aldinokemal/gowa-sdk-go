# OffsetPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limit** | **int32** | Page size applied to this response. 0 means the list was returned without a page limit. | 
**Offset** | **int64** |  | 
**Total** | **int64** | Number of matching items across all pages within this operation&#39;s scope. | 

## Methods

### NewOffsetPagination

`func NewOffsetPagination(limit int32, offset int64, total int64, ) *OffsetPagination`

NewOffsetPagination instantiates a new OffsetPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOffsetPaginationWithDefaults

`func NewOffsetPaginationWithDefaults() *OffsetPagination`

NewOffsetPaginationWithDefaults instantiates a new OffsetPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimit

`func (o *OffsetPagination) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *OffsetPagination) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *OffsetPagination) SetLimit(v int32)`

SetLimit sets Limit field to given value.


### GetOffset

`func (o *OffsetPagination) GetOffset() int64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *OffsetPagination) GetOffsetOk() (*int64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *OffsetPagination) SetOffset(v int64)`

SetOffset sets Offset field to given value.


### GetTotal

`func (o *OffsetPagination) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *OffsetPagination) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *OffsetPagination) SetTotal(v int64)`

SetTotal sets Total field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


