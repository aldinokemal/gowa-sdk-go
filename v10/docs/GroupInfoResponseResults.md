# GroupInfoResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jid** | **string** |  | 
**Name** | **string** |  | 
**NameSetAt** | Pointer to **time.Time** |  | [optional] 
**Topic** | Pointer to **string** |  | [optional] 
**TopicSetAt** | Pointer to **time.Time** |  | [optional] 
**TopicDeleted** | Pointer to **bool** |  | [optional] 
**OwnerJid** | Pointer to **string** |  | [optional] 
**OwnerPn** | Pointer to **string** | Owner phone JID when WhatsApp sends it next to a LID owner | [optional] 
**CreatedAt** | **time.Time** |  | 
**CreatorCountryCode** | Pointer to **string** |  | [optional] 
**ParticipantCount** | **int32** |  | 
**AdminCount** | **int32** |  | 
**IsLocked** | Pointer to **bool** | Only admins can edit group info | [optional] 
**IsAnnounce** | Pointer to **bool** | Only admins can send messages | [optional] 
**IsEphemeral** | Pointer to **bool** |  | [optional] 
**DisappearingTimer** | Pointer to **int32** | Disappearing messages timer in seconds | [optional] 
**IsIncognito** | Pointer to **bool** |  | [optional] 
**IsJoinApprovalRequired** | Pointer to **bool** |  | [optional] 
**MemberAddMode** | Pointer to **string** |  | [optional] 
**AddressingMode** | Pointer to **string** |  | [optional] 
**IsParent** | Pointer to **bool** | The group is a community | [optional] 
**LinkedParentJid** | Pointer to **string** | Community this group belongs to | [optional] 
**IsDefaultSubGroup** | Pointer to **bool** |  | [optional] 
**IsSuspended** | Pointer to **bool** |  | [optional] 

## Methods

### NewGroupInfoResponseResults

`func NewGroupInfoResponseResults(jid string, name string, createdAt time.Time, participantCount int32, adminCount int32, ) *GroupInfoResponseResults`

NewGroupInfoResponseResults instantiates a new GroupInfoResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupInfoResponseResultsWithDefaults

`func NewGroupInfoResponseResultsWithDefaults() *GroupInfoResponseResults`

NewGroupInfoResponseResultsWithDefaults instantiates a new GroupInfoResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJid

`func (o *GroupInfoResponseResults) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *GroupInfoResponseResults) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *GroupInfoResponseResults) SetJid(v string)`

SetJid sets Jid field to given value.


### GetName

`func (o *GroupInfoResponseResults) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GroupInfoResponseResults) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GroupInfoResponseResults) SetName(v string)`

SetName sets Name field to given value.


### GetNameSetAt

`func (o *GroupInfoResponseResults) GetNameSetAt() time.Time`

GetNameSetAt returns the NameSetAt field if non-nil, zero value otherwise.

### GetNameSetAtOk

`func (o *GroupInfoResponseResults) GetNameSetAtOk() (*time.Time, bool)`

GetNameSetAtOk returns a tuple with the NameSetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameSetAt

`func (o *GroupInfoResponseResults) SetNameSetAt(v time.Time)`

SetNameSetAt sets NameSetAt field to given value.

### HasNameSetAt

`func (o *GroupInfoResponseResults) HasNameSetAt() bool`

HasNameSetAt returns a boolean if a field has been set.

### GetTopic

`func (o *GroupInfoResponseResults) GetTopic() string`

GetTopic returns the Topic field if non-nil, zero value otherwise.

### GetTopicOk

`func (o *GroupInfoResponseResults) GetTopicOk() (*string, bool)`

GetTopicOk returns a tuple with the Topic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopic

`func (o *GroupInfoResponseResults) SetTopic(v string)`

SetTopic sets Topic field to given value.

### HasTopic

`func (o *GroupInfoResponseResults) HasTopic() bool`

HasTopic returns a boolean if a field has been set.

### GetTopicSetAt

`func (o *GroupInfoResponseResults) GetTopicSetAt() time.Time`

GetTopicSetAt returns the TopicSetAt field if non-nil, zero value otherwise.

### GetTopicSetAtOk

`func (o *GroupInfoResponseResults) GetTopicSetAtOk() (*time.Time, bool)`

GetTopicSetAtOk returns a tuple with the TopicSetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicSetAt

`func (o *GroupInfoResponseResults) SetTopicSetAt(v time.Time)`

SetTopicSetAt sets TopicSetAt field to given value.

### HasTopicSetAt

`func (o *GroupInfoResponseResults) HasTopicSetAt() bool`

HasTopicSetAt returns a boolean if a field has been set.

### GetTopicDeleted

`func (o *GroupInfoResponseResults) GetTopicDeleted() bool`

GetTopicDeleted returns the TopicDeleted field if non-nil, zero value otherwise.

### GetTopicDeletedOk

`func (o *GroupInfoResponseResults) GetTopicDeletedOk() (*bool, bool)`

GetTopicDeletedOk returns a tuple with the TopicDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicDeleted

`func (o *GroupInfoResponseResults) SetTopicDeleted(v bool)`

SetTopicDeleted sets TopicDeleted field to given value.

### HasTopicDeleted

`func (o *GroupInfoResponseResults) HasTopicDeleted() bool`

HasTopicDeleted returns a boolean if a field has been set.

### GetOwnerJid

`func (o *GroupInfoResponseResults) GetOwnerJid() string`

GetOwnerJid returns the OwnerJid field if non-nil, zero value otherwise.

### GetOwnerJidOk

`func (o *GroupInfoResponseResults) GetOwnerJidOk() (*string, bool)`

GetOwnerJidOk returns a tuple with the OwnerJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerJid

`func (o *GroupInfoResponseResults) SetOwnerJid(v string)`

SetOwnerJid sets OwnerJid field to given value.

### HasOwnerJid

`func (o *GroupInfoResponseResults) HasOwnerJid() bool`

HasOwnerJid returns a boolean if a field has been set.

### GetOwnerPn

`func (o *GroupInfoResponseResults) GetOwnerPn() string`

GetOwnerPn returns the OwnerPn field if non-nil, zero value otherwise.

### GetOwnerPnOk

`func (o *GroupInfoResponseResults) GetOwnerPnOk() (*string, bool)`

GetOwnerPnOk returns a tuple with the OwnerPn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerPn

`func (o *GroupInfoResponseResults) SetOwnerPn(v string)`

SetOwnerPn sets OwnerPn field to given value.

### HasOwnerPn

`func (o *GroupInfoResponseResults) HasOwnerPn() bool`

HasOwnerPn returns a boolean if a field has been set.

### GetCreatedAt

`func (o *GroupInfoResponseResults) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GroupInfoResponseResults) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GroupInfoResponseResults) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetCreatorCountryCode

`func (o *GroupInfoResponseResults) GetCreatorCountryCode() string`

GetCreatorCountryCode returns the CreatorCountryCode field if non-nil, zero value otherwise.

### GetCreatorCountryCodeOk

`func (o *GroupInfoResponseResults) GetCreatorCountryCodeOk() (*string, bool)`

GetCreatorCountryCodeOk returns a tuple with the CreatorCountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorCountryCode

`func (o *GroupInfoResponseResults) SetCreatorCountryCode(v string)`

SetCreatorCountryCode sets CreatorCountryCode field to given value.

### HasCreatorCountryCode

`func (o *GroupInfoResponseResults) HasCreatorCountryCode() bool`

HasCreatorCountryCode returns a boolean if a field has been set.

### GetParticipantCount

`func (o *GroupInfoResponseResults) GetParticipantCount() int32`

GetParticipantCount returns the ParticipantCount field if non-nil, zero value otherwise.

### GetParticipantCountOk

`func (o *GroupInfoResponseResults) GetParticipantCountOk() (*int32, bool)`

GetParticipantCountOk returns a tuple with the ParticipantCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipantCount

`func (o *GroupInfoResponseResults) SetParticipantCount(v int32)`

SetParticipantCount sets ParticipantCount field to given value.


### GetAdminCount

`func (o *GroupInfoResponseResults) GetAdminCount() int32`

GetAdminCount returns the AdminCount field if non-nil, zero value otherwise.

### GetAdminCountOk

`func (o *GroupInfoResponseResults) GetAdminCountOk() (*int32, bool)`

GetAdminCountOk returns a tuple with the AdminCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdminCount

`func (o *GroupInfoResponseResults) SetAdminCount(v int32)`

SetAdminCount sets AdminCount field to given value.


### GetIsLocked

`func (o *GroupInfoResponseResults) GetIsLocked() bool`

GetIsLocked returns the IsLocked field if non-nil, zero value otherwise.

### GetIsLockedOk

`func (o *GroupInfoResponseResults) GetIsLockedOk() (*bool, bool)`

GetIsLockedOk returns a tuple with the IsLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsLocked

`func (o *GroupInfoResponseResults) SetIsLocked(v bool)`

SetIsLocked sets IsLocked field to given value.

### HasIsLocked

`func (o *GroupInfoResponseResults) HasIsLocked() bool`

HasIsLocked returns a boolean if a field has been set.

### GetIsAnnounce

`func (o *GroupInfoResponseResults) GetIsAnnounce() bool`

GetIsAnnounce returns the IsAnnounce field if non-nil, zero value otherwise.

### GetIsAnnounceOk

`func (o *GroupInfoResponseResults) GetIsAnnounceOk() (*bool, bool)`

GetIsAnnounceOk returns a tuple with the IsAnnounce field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAnnounce

`func (o *GroupInfoResponseResults) SetIsAnnounce(v bool)`

SetIsAnnounce sets IsAnnounce field to given value.

### HasIsAnnounce

`func (o *GroupInfoResponseResults) HasIsAnnounce() bool`

HasIsAnnounce returns a boolean if a field has been set.

### GetIsEphemeral

`func (o *GroupInfoResponseResults) GetIsEphemeral() bool`

GetIsEphemeral returns the IsEphemeral field if non-nil, zero value otherwise.

### GetIsEphemeralOk

`func (o *GroupInfoResponseResults) GetIsEphemeralOk() (*bool, bool)`

GetIsEphemeralOk returns a tuple with the IsEphemeral field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEphemeral

`func (o *GroupInfoResponseResults) SetIsEphemeral(v bool)`

SetIsEphemeral sets IsEphemeral field to given value.

### HasIsEphemeral

`func (o *GroupInfoResponseResults) HasIsEphemeral() bool`

HasIsEphemeral returns a boolean if a field has been set.

### GetDisappearingTimer

`func (o *GroupInfoResponseResults) GetDisappearingTimer() int32`

GetDisappearingTimer returns the DisappearingTimer field if non-nil, zero value otherwise.

### GetDisappearingTimerOk

`func (o *GroupInfoResponseResults) GetDisappearingTimerOk() (*int32, bool)`

GetDisappearingTimerOk returns a tuple with the DisappearingTimer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisappearingTimer

`func (o *GroupInfoResponseResults) SetDisappearingTimer(v int32)`

SetDisappearingTimer sets DisappearingTimer field to given value.

### HasDisappearingTimer

`func (o *GroupInfoResponseResults) HasDisappearingTimer() bool`

HasDisappearingTimer returns a boolean if a field has been set.

### GetIsIncognito

`func (o *GroupInfoResponseResults) GetIsIncognito() bool`

GetIsIncognito returns the IsIncognito field if non-nil, zero value otherwise.

### GetIsIncognitoOk

`func (o *GroupInfoResponseResults) GetIsIncognitoOk() (*bool, bool)`

GetIsIncognitoOk returns a tuple with the IsIncognito field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIncognito

`func (o *GroupInfoResponseResults) SetIsIncognito(v bool)`

SetIsIncognito sets IsIncognito field to given value.

### HasIsIncognito

`func (o *GroupInfoResponseResults) HasIsIncognito() bool`

HasIsIncognito returns a boolean if a field has been set.

### GetIsJoinApprovalRequired

`func (o *GroupInfoResponseResults) GetIsJoinApprovalRequired() bool`

GetIsJoinApprovalRequired returns the IsJoinApprovalRequired field if non-nil, zero value otherwise.

### GetIsJoinApprovalRequiredOk

`func (o *GroupInfoResponseResults) GetIsJoinApprovalRequiredOk() (*bool, bool)`

GetIsJoinApprovalRequiredOk returns a tuple with the IsJoinApprovalRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsJoinApprovalRequired

`func (o *GroupInfoResponseResults) SetIsJoinApprovalRequired(v bool)`

SetIsJoinApprovalRequired sets IsJoinApprovalRequired field to given value.

### HasIsJoinApprovalRequired

`func (o *GroupInfoResponseResults) HasIsJoinApprovalRequired() bool`

HasIsJoinApprovalRequired returns a boolean if a field has been set.

### GetMemberAddMode

`func (o *GroupInfoResponseResults) GetMemberAddMode() string`

GetMemberAddMode returns the MemberAddMode field if non-nil, zero value otherwise.

### GetMemberAddModeOk

`func (o *GroupInfoResponseResults) GetMemberAddModeOk() (*string, bool)`

GetMemberAddModeOk returns a tuple with the MemberAddMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemberAddMode

`func (o *GroupInfoResponseResults) SetMemberAddMode(v string)`

SetMemberAddMode sets MemberAddMode field to given value.

### HasMemberAddMode

`func (o *GroupInfoResponseResults) HasMemberAddMode() bool`

HasMemberAddMode returns a boolean if a field has been set.

### GetAddressingMode

`func (o *GroupInfoResponseResults) GetAddressingMode() string`

GetAddressingMode returns the AddressingMode field if non-nil, zero value otherwise.

### GetAddressingModeOk

`func (o *GroupInfoResponseResults) GetAddressingModeOk() (*string, bool)`

GetAddressingModeOk returns a tuple with the AddressingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressingMode

`func (o *GroupInfoResponseResults) SetAddressingMode(v string)`

SetAddressingMode sets AddressingMode field to given value.

### HasAddressingMode

`func (o *GroupInfoResponseResults) HasAddressingMode() bool`

HasAddressingMode returns a boolean if a field has been set.

### GetIsParent

`func (o *GroupInfoResponseResults) GetIsParent() bool`

GetIsParent returns the IsParent field if non-nil, zero value otherwise.

### GetIsParentOk

`func (o *GroupInfoResponseResults) GetIsParentOk() (*bool, bool)`

GetIsParentOk returns a tuple with the IsParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsParent

`func (o *GroupInfoResponseResults) SetIsParent(v bool)`

SetIsParent sets IsParent field to given value.

### HasIsParent

`func (o *GroupInfoResponseResults) HasIsParent() bool`

HasIsParent returns a boolean if a field has been set.

### GetLinkedParentJid

`func (o *GroupInfoResponseResults) GetLinkedParentJid() string`

GetLinkedParentJid returns the LinkedParentJid field if non-nil, zero value otherwise.

### GetLinkedParentJidOk

`func (o *GroupInfoResponseResults) GetLinkedParentJidOk() (*string, bool)`

GetLinkedParentJidOk returns a tuple with the LinkedParentJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkedParentJid

`func (o *GroupInfoResponseResults) SetLinkedParentJid(v string)`

SetLinkedParentJid sets LinkedParentJid field to given value.

### HasLinkedParentJid

`func (o *GroupInfoResponseResults) HasLinkedParentJid() bool`

HasLinkedParentJid returns a boolean if a field has been set.

### GetIsDefaultSubGroup

`func (o *GroupInfoResponseResults) GetIsDefaultSubGroup() bool`

GetIsDefaultSubGroup returns the IsDefaultSubGroup field if non-nil, zero value otherwise.

### GetIsDefaultSubGroupOk

`func (o *GroupInfoResponseResults) GetIsDefaultSubGroupOk() (*bool, bool)`

GetIsDefaultSubGroupOk returns a tuple with the IsDefaultSubGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultSubGroup

`func (o *GroupInfoResponseResults) SetIsDefaultSubGroup(v bool)`

SetIsDefaultSubGroup sets IsDefaultSubGroup field to given value.

### HasIsDefaultSubGroup

`func (o *GroupInfoResponseResults) HasIsDefaultSubGroup() bool`

HasIsDefaultSubGroup returns a boolean if a field has been set.

### GetIsSuspended

`func (o *GroupInfoResponseResults) GetIsSuspended() bool`

GetIsSuspended returns the IsSuspended field if non-nil, zero value otherwise.

### GetIsSuspendedOk

`func (o *GroupInfoResponseResults) GetIsSuspendedOk() (*bool, bool)`

GetIsSuspendedOk returns a tuple with the IsSuspended field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSuspended

`func (o *GroupInfoResponseResults) SetIsSuspended(v bool)`

SetIsSuspended sets IsSuspended field to given value.

### HasIsSuspended

`func (o *GroupInfoResponseResults) HasIsSuspended() bool`

HasIsSuspended returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


