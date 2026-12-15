# UserMyGroupItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jid** | **string** |  | 
**Name** | **string** |  | 
**ParticipantCount** | **int32** |  | 
**CreatedAt** | **time.Time** |  | 
**Participants** | Pointer to [**[]GroupParticipantItem**](GroupParticipantItem.md) | Only with &#x60;participants&#x3D;true&#x60;. Omits &#x60;display_name&#x60;. | [optional] 

## Methods

### NewUserMyGroupItem

`func NewUserMyGroupItem(jid string, name string, participantCount int32, createdAt time.Time, ) *UserMyGroupItem`

NewUserMyGroupItem instantiates a new UserMyGroupItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserMyGroupItemWithDefaults

`func NewUserMyGroupItemWithDefaults() *UserMyGroupItem`

NewUserMyGroupItemWithDefaults instantiates a new UserMyGroupItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJid

`func (o *UserMyGroupItem) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *UserMyGroupItem) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *UserMyGroupItem) SetJid(v string)`

SetJid sets Jid field to given value.


### GetName

`func (o *UserMyGroupItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UserMyGroupItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UserMyGroupItem) SetName(v string)`

SetName sets Name field to given value.


### GetParticipantCount

`func (o *UserMyGroupItem) GetParticipantCount() int32`

GetParticipantCount returns the ParticipantCount field if non-nil, zero value otherwise.

### GetParticipantCountOk

`func (o *UserMyGroupItem) GetParticipantCountOk() (*int32, bool)`

GetParticipantCountOk returns a tuple with the ParticipantCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipantCount

`func (o *UserMyGroupItem) SetParticipantCount(v int32)`

SetParticipantCount sets ParticipantCount field to given value.


### GetCreatedAt

`func (o *UserMyGroupItem) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *UserMyGroupItem) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *UserMyGroupItem) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetParticipants

`func (o *UserMyGroupItem) GetParticipants() []GroupParticipantItem`

GetParticipants returns the Participants field if non-nil, zero value otherwise.

### GetParticipantsOk

`func (o *UserMyGroupItem) GetParticipantsOk() (*[]GroupParticipantItem, bool)`

GetParticipantsOk returns a tuple with the Participants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipants

`func (o *UserMyGroupItem) SetParticipants(v []GroupParticipantItem)`

SetParticipants sets Participants field to given value.

### HasParticipants

`func (o *UserMyGroupItem) HasParticipants() bool`

HasParticipants returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


