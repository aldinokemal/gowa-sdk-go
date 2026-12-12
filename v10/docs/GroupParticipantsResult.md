# GroupParticipantsResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupId** | **string** |  | 
**Name** | **string** |  | 
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 
**Data** | [**[]GroupParticipantItem**](GroupParticipantItem.md) |  | 

## Methods

### NewGroupParticipantsResult

`func NewGroupParticipantsResult(groupId string, name string, pagination OffsetPagination, data []GroupParticipantItem, ) *GroupParticipantsResult`

NewGroupParticipantsResult instantiates a new GroupParticipantsResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupParticipantsResultWithDefaults

`func NewGroupParticipantsResultWithDefaults() *GroupParticipantsResult`

NewGroupParticipantsResultWithDefaults instantiates a new GroupParticipantsResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupId

`func (o *GroupParticipantsResult) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *GroupParticipantsResult) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *GroupParticipantsResult) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.


### GetName

`func (o *GroupParticipantsResult) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GroupParticipantsResult) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GroupParticipantsResult) SetName(v string)`

SetName sets Name field to given value.


### GetPagination

`func (o *GroupParticipantsResult) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *GroupParticipantsResult) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *GroupParticipantsResult) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.


### GetData

`func (o *GroupParticipantsResult) GetData() []GroupParticipantItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GroupParticipantsResult) GetDataOk() (*[]GroupParticipantItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GroupParticipantsResult) SetData(v []GroupParticipantItem)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


