# UserGroupResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 
**Data** | [**[]UserMyGroupItem**](UserMyGroupItem.md) |  | 

## Methods

### NewUserGroupResponseResults

`func NewUserGroupResponseResults(pagination OffsetPagination, data []UserMyGroupItem, ) *UserGroupResponseResults`

NewUserGroupResponseResults instantiates a new UserGroupResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserGroupResponseResultsWithDefaults

`func NewUserGroupResponseResultsWithDefaults() *UserGroupResponseResults`

NewUserGroupResponseResultsWithDefaults instantiates a new UserGroupResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPagination

`func (o *UserGroupResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *UserGroupResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *UserGroupResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.


### GetData

`func (o *UserGroupResponseResults) GetData() []UserMyGroupItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UserGroupResponseResults) GetDataOk() (*[]UserMyGroupItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UserGroupResponseResults) SetData(v []UserMyGroupItem)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


