# SetGroupJoinApprovalRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupId** | **string** |  | 
**JoinApproval** | **bool** |  | 

## Methods

### NewSetGroupJoinApprovalRequest

`func NewSetGroupJoinApprovalRequest(groupId string, joinApproval bool, ) *SetGroupJoinApprovalRequest`

NewSetGroupJoinApprovalRequest instantiates a new SetGroupJoinApprovalRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetGroupJoinApprovalRequestWithDefaults

`func NewSetGroupJoinApprovalRequestWithDefaults() *SetGroupJoinApprovalRequest`

NewSetGroupJoinApprovalRequestWithDefaults instantiates a new SetGroupJoinApprovalRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupId

`func (o *SetGroupJoinApprovalRequest) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *SetGroupJoinApprovalRequest) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *SetGroupJoinApprovalRequest) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.


### GetJoinApproval

`func (o *SetGroupJoinApprovalRequest) GetJoinApproval() bool`

GetJoinApproval returns the JoinApproval field if non-nil, zero value otherwise.

### GetJoinApprovalOk

`func (o *SetGroupJoinApprovalRequest) GetJoinApprovalOk() (*bool, bool)`

GetJoinApprovalOk returns a tuple with the JoinApproval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJoinApproval

`func (o *SetGroupJoinApprovalRequest) SetJoinApproval(v bool)`

SetJoinApproval sets JoinApproval field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


