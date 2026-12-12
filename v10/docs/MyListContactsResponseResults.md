# MyListContactsResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 
**Data** | [**[]MyListContacts**](MyListContacts.md) |  | 

## Methods

### NewMyListContactsResponseResults

`func NewMyListContactsResponseResults(pagination OffsetPagination, data []MyListContacts, ) *MyListContactsResponseResults`

NewMyListContactsResponseResults instantiates a new MyListContactsResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyListContactsResponseResultsWithDefaults

`func NewMyListContactsResponseResultsWithDefaults() *MyListContactsResponseResults`

NewMyListContactsResponseResultsWithDefaults instantiates a new MyListContactsResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPagination

`func (o *MyListContactsResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *MyListContactsResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *MyListContactsResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.


### GetData

`func (o *MyListContactsResponseResults) GetData() []MyListContacts`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MyListContactsResponseResults) GetDataOk() (*[]MyListContacts, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MyListContactsResponseResults) SetData(v []MyListContacts)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


