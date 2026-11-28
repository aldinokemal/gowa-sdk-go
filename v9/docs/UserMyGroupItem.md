# UserMyGroupItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**JID** | Pointer to **string** |  | [optional] 
**OwnerJID** | Pointer to **string** |  | [optional] 
**OwnerPN** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**NameSetAt** | Pointer to **time.Time** |  | [optional] 
**NameSetBy** | Pointer to **string** |  | [optional] 
**NameSetByPN** | Pointer to **string** |  | [optional] 
**GroupCreated** | Pointer to **time.Time** |  | [optional] 
**CreatorCountryCode** | Pointer to **string** |  | [optional] 
**ParticipantVersionID** | Pointer to **string** |  | [optional] 
**ParticipantCount** | Pointer to **int32** |  | [optional] 
**Participants** | Pointer to [**[]JoinedGroupParticipant**](JoinedGroupParticipant.md) |  | [optional] 
**MemberAddMode** | Pointer to **string** |  | [optional] 
**Suspended** | Pointer to **bool** |  | [optional] 
**AddressingMode** | Pointer to **string** |  | [optional] 
**IsLocked** | Pointer to **bool** |  | [optional] 
**IsAnnounce** | Pointer to **bool** |  | [optional] 
**AnnounceVersionID** | Pointer to **string** |  | [optional] 
**IsEphemeral** | Pointer to **bool** |  | [optional] 
**DisappearingTimer** | Pointer to **int32** |  | [optional] 
**IsIncognito** | Pointer to **bool** |  | [optional] 
**IsJoinApprovalRequired** | Pointer to **bool** |  | [optional] 
**DefaultMembershipApprovalMode** | Pointer to **string** |  | [optional] 
**IsParent** | Pointer to **bool** |  | [optional] 
**LinkedParentJID** | Pointer to **string** |  | [optional] 
**IsDefaultSubGroup** | Pointer to **bool** |  | [optional] 
**Topic** | Pointer to **string** |  | [optional] 
**TopicID** | Pointer to **string** |  | [optional] 
**TopicDeleted** | Pointer to **bool** |  | [optional] 
**TopicSetAt** | Pointer to **time.Time** |  | [optional] 
**TopicSetBy** | Pointer to **string** |  | [optional] 
**TopicSetByPN** | Pointer to **string** |  | [optional] 

## Methods

### NewUserMyGroupItem

`func NewUserMyGroupItem() *UserMyGroupItem`

NewUserMyGroupItem instantiates a new UserMyGroupItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserMyGroupItemWithDefaults

`func NewUserMyGroupItemWithDefaults() *UserMyGroupItem`

NewUserMyGroupItemWithDefaults instantiates a new UserMyGroupItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJID

`func (o *UserMyGroupItem) GetJID() string`

GetJID returns the JID field if non-nil, zero value otherwise.

### GetJIDOk

`func (o *UserMyGroupItem) GetJIDOk() (*string, bool)`

GetJIDOk returns a tuple with the JID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJID

`func (o *UserMyGroupItem) SetJID(v string)`

SetJID sets JID field to given value.

### HasJID

`func (o *UserMyGroupItem) HasJID() bool`

HasJID returns a boolean if a field has been set.

### GetOwnerJID

`func (o *UserMyGroupItem) GetOwnerJID() string`

GetOwnerJID returns the OwnerJID field if non-nil, zero value otherwise.

### GetOwnerJIDOk

`func (o *UserMyGroupItem) GetOwnerJIDOk() (*string, bool)`

GetOwnerJIDOk returns a tuple with the OwnerJID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerJID

`func (o *UserMyGroupItem) SetOwnerJID(v string)`

SetOwnerJID sets OwnerJID field to given value.

### HasOwnerJID

`func (o *UserMyGroupItem) HasOwnerJID() bool`

HasOwnerJID returns a boolean if a field has been set.

### GetOwnerPN

`func (o *UserMyGroupItem) GetOwnerPN() string`

GetOwnerPN returns the OwnerPN field if non-nil, zero value otherwise.

### GetOwnerPNOk

`func (o *UserMyGroupItem) GetOwnerPNOk() (*string, bool)`

GetOwnerPNOk returns a tuple with the OwnerPN field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerPN

`func (o *UserMyGroupItem) SetOwnerPN(v string)`

SetOwnerPN sets OwnerPN field to given value.

### HasOwnerPN

`func (o *UserMyGroupItem) HasOwnerPN() bool`

HasOwnerPN returns a boolean if a field has been set.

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

### HasName

`func (o *UserMyGroupItem) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNameSetAt

`func (o *UserMyGroupItem) GetNameSetAt() time.Time`

GetNameSetAt returns the NameSetAt field if non-nil, zero value otherwise.

### GetNameSetAtOk

`func (o *UserMyGroupItem) GetNameSetAtOk() (*time.Time, bool)`

GetNameSetAtOk returns a tuple with the NameSetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameSetAt

`func (o *UserMyGroupItem) SetNameSetAt(v time.Time)`

SetNameSetAt sets NameSetAt field to given value.

### HasNameSetAt

`func (o *UserMyGroupItem) HasNameSetAt() bool`

HasNameSetAt returns a boolean if a field has been set.

### GetNameSetBy

`func (o *UserMyGroupItem) GetNameSetBy() string`

GetNameSetBy returns the NameSetBy field if non-nil, zero value otherwise.

### GetNameSetByOk

`func (o *UserMyGroupItem) GetNameSetByOk() (*string, bool)`

GetNameSetByOk returns a tuple with the NameSetBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameSetBy

`func (o *UserMyGroupItem) SetNameSetBy(v string)`

SetNameSetBy sets NameSetBy field to given value.

### HasNameSetBy

`func (o *UserMyGroupItem) HasNameSetBy() bool`

HasNameSetBy returns a boolean if a field has been set.

### GetNameSetByPN

`func (o *UserMyGroupItem) GetNameSetByPN() string`

GetNameSetByPN returns the NameSetByPN field if non-nil, zero value otherwise.

### GetNameSetByPNOk

`func (o *UserMyGroupItem) GetNameSetByPNOk() (*string, bool)`

GetNameSetByPNOk returns a tuple with the NameSetByPN field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameSetByPN

`func (o *UserMyGroupItem) SetNameSetByPN(v string)`

SetNameSetByPN sets NameSetByPN field to given value.

### HasNameSetByPN

`func (o *UserMyGroupItem) HasNameSetByPN() bool`

HasNameSetByPN returns a boolean if a field has been set.

### GetGroupCreated

`func (o *UserMyGroupItem) GetGroupCreated() time.Time`

GetGroupCreated returns the GroupCreated field if non-nil, zero value otherwise.

### GetGroupCreatedOk

`func (o *UserMyGroupItem) GetGroupCreatedOk() (*time.Time, bool)`

GetGroupCreatedOk returns a tuple with the GroupCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupCreated

`func (o *UserMyGroupItem) SetGroupCreated(v time.Time)`

SetGroupCreated sets GroupCreated field to given value.

### HasGroupCreated

`func (o *UserMyGroupItem) HasGroupCreated() bool`

HasGroupCreated returns a boolean if a field has been set.

### GetCreatorCountryCode

`func (o *UserMyGroupItem) GetCreatorCountryCode() string`

GetCreatorCountryCode returns the CreatorCountryCode field if non-nil, zero value otherwise.

### GetCreatorCountryCodeOk

`func (o *UserMyGroupItem) GetCreatorCountryCodeOk() (*string, bool)`

GetCreatorCountryCodeOk returns a tuple with the CreatorCountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorCountryCode

`func (o *UserMyGroupItem) SetCreatorCountryCode(v string)`

SetCreatorCountryCode sets CreatorCountryCode field to given value.

### HasCreatorCountryCode

`func (o *UserMyGroupItem) HasCreatorCountryCode() bool`

HasCreatorCountryCode returns a boolean if a field has been set.

### GetParticipantVersionID

`func (o *UserMyGroupItem) GetParticipantVersionID() string`

GetParticipantVersionID returns the ParticipantVersionID field if non-nil, zero value otherwise.

### GetParticipantVersionIDOk

`func (o *UserMyGroupItem) GetParticipantVersionIDOk() (*string, bool)`

GetParticipantVersionIDOk returns a tuple with the ParticipantVersionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipantVersionID

`func (o *UserMyGroupItem) SetParticipantVersionID(v string)`

SetParticipantVersionID sets ParticipantVersionID field to given value.

### HasParticipantVersionID

`func (o *UserMyGroupItem) HasParticipantVersionID() bool`

HasParticipantVersionID returns a boolean if a field has been set.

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

### HasParticipantCount

`func (o *UserMyGroupItem) HasParticipantCount() bool`

HasParticipantCount returns a boolean if a field has been set.

### GetParticipants

`func (o *UserMyGroupItem) GetParticipants() []JoinedGroupParticipant`

GetParticipants returns the Participants field if non-nil, zero value otherwise.

### GetParticipantsOk

`func (o *UserMyGroupItem) GetParticipantsOk() (*[]JoinedGroupParticipant, bool)`

GetParticipantsOk returns a tuple with the Participants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParticipants

`func (o *UserMyGroupItem) SetParticipants(v []JoinedGroupParticipant)`

SetParticipants sets Participants field to given value.

### HasParticipants

`func (o *UserMyGroupItem) HasParticipants() bool`

HasParticipants returns a boolean if a field has been set.

### GetMemberAddMode

`func (o *UserMyGroupItem) GetMemberAddMode() string`

GetMemberAddMode returns the MemberAddMode field if non-nil, zero value otherwise.

### GetMemberAddModeOk

`func (o *UserMyGroupItem) GetMemberAddModeOk() (*string, bool)`

GetMemberAddModeOk returns a tuple with the MemberAddMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemberAddMode

`func (o *UserMyGroupItem) SetMemberAddMode(v string)`

SetMemberAddMode sets MemberAddMode field to given value.

### HasMemberAddMode

`func (o *UserMyGroupItem) HasMemberAddMode() bool`

HasMemberAddMode returns a boolean if a field has been set.

### GetSuspended

`func (o *UserMyGroupItem) GetSuspended() bool`

GetSuspended returns the Suspended field if non-nil, zero value otherwise.

### GetSuspendedOk

`func (o *UserMyGroupItem) GetSuspendedOk() (*bool, bool)`

GetSuspendedOk returns a tuple with the Suspended field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuspended

`func (o *UserMyGroupItem) SetSuspended(v bool)`

SetSuspended sets Suspended field to given value.

### HasSuspended

`func (o *UserMyGroupItem) HasSuspended() bool`

HasSuspended returns a boolean if a field has been set.

### GetAddressingMode

`func (o *UserMyGroupItem) GetAddressingMode() string`

GetAddressingMode returns the AddressingMode field if non-nil, zero value otherwise.

### GetAddressingModeOk

`func (o *UserMyGroupItem) GetAddressingModeOk() (*string, bool)`

GetAddressingModeOk returns a tuple with the AddressingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressingMode

`func (o *UserMyGroupItem) SetAddressingMode(v string)`

SetAddressingMode sets AddressingMode field to given value.

### HasAddressingMode

`func (o *UserMyGroupItem) HasAddressingMode() bool`

HasAddressingMode returns a boolean if a field has been set.

### GetIsLocked

`func (o *UserMyGroupItem) GetIsLocked() bool`

GetIsLocked returns the IsLocked field if non-nil, zero value otherwise.

### GetIsLockedOk

`func (o *UserMyGroupItem) GetIsLockedOk() (*bool, bool)`

GetIsLockedOk returns a tuple with the IsLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsLocked

`func (o *UserMyGroupItem) SetIsLocked(v bool)`

SetIsLocked sets IsLocked field to given value.

### HasIsLocked

`func (o *UserMyGroupItem) HasIsLocked() bool`

HasIsLocked returns a boolean if a field has been set.

### GetIsAnnounce

`func (o *UserMyGroupItem) GetIsAnnounce() bool`

GetIsAnnounce returns the IsAnnounce field if non-nil, zero value otherwise.

### GetIsAnnounceOk

`func (o *UserMyGroupItem) GetIsAnnounceOk() (*bool, bool)`

GetIsAnnounceOk returns a tuple with the IsAnnounce field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAnnounce

`func (o *UserMyGroupItem) SetIsAnnounce(v bool)`

SetIsAnnounce sets IsAnnounce field to given value.

### HasIsAnnounce

`func (o *UserMyGroupItem) HasIsAnnounce() bool`

HasIsAnnounce returns a boolean if a field has been set.

### GetAnnounceVersionID

`func (o *UserMyGroupItem) GetAnnounceVersionID() string`

GetAnnounceVersionID returns the AnnounceVersionID field if non-nil, zero value otherwise.

### GetAnnounceVersionIDOk

`func (o *UserMyGroupItem) GetAnnounceVersionIDOk() (*string, bool)`

GetAnnounceVersionIDOk returns a tuple with the AnnounceVersionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnnounceVersionID

`func (o *UserMyGroupItem) SetAnnounceVersionID(v string)`

SetAnnounceVersionID sets AnnounceVersionID field to given value.

### HasAnnounceVersionID

`func (o *UserMyGroupItem) HasAnnounceVersionID() bool`

HasAnnounceVersionID returns a boolean if a field has been set.

### GetIsEphemeral

`func (o *UserMyGroupItem) GetIsEphemeral() bool`

GetIsEphemeral returns the IsEphemeral field if non-nil, zero value otherwise.

### GetIsEphemeralOk

`func (o *UserMyGroupItem) GetIsEphemeralOk() (*bool, bool)`

GetIsEphemeralOk returns a tuple with the IsEphemeral field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEphemeral

`func (o *UserMyGroupItem) SetIsEphemeral(v bool)`

SetIsEphemeral sets IsEphemeral field to given value.

### HasIsEphemeral

`func (o *UserMyGroupItem) HasIsEphemeral() bool`

HasIsEphemeral returns a boolean if a field has been set.

### GetDisappearingTimer

`func (o *UserMyGroupItem) GetDisappearingTimer() int32`

GetDisappearingTimer returns the DisappearingTimer field if non-nil, zero value otherwise.

### GetDisappearingTimerOk

`func (o *UserMyGroupItem) GetDisappearingTimerOk() (*int32, bool)`

GetDisappearingTimerOk returns a tuple with the DisappearingTimer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisappearingTimer

`func (o *UserMyGroupItem) SetDisappearingTimer(v int32)`

SetDisappearingTimer sets DisappearingTimer field to given value.

### HasDisappearingTimer

`func (o *UserMyGroupItem) HasDisappearingTimer() bool`

HasDisappearingTimer returns a boolean if a field has been set.

### GetIsIncognito

`func (o *UserMyGroupItem) GetIsIncognito() bool`

GetIsIncognito returns the IsIncognito field if non-nil, zero value otherwise.

### GetIsIncognitoOk

`func (o *UserMyGroupItem) GetIsIncognitoOk() (*bool, bool)`

GetIsIncognitoOk returns a tuple with the IsIncognito field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIncognito

`func (o *UserMyGroupItem) SetIsIncognito(v bool)`

SetIsIncognito sets IsIncognito field to given value.

### HasIsIncognito

`func (o *UserMyGroupItem) HasIsIncognito() bool`

HasIsIncognito returns a boolean if a field has been set.

### GetIsJoinApprovalRequired

`func (o *UserMyGroupItem) GetIsJoinApprovalRequired() bool`

GetIsJoinApprovalRequired returns the IsJoinApprovalRequired field if non-nil, zero value otherwise.

### GetIsJoinApprovalRequiredOk

`func (o *UserMyGroupItem) GetIsJoinApprovalRequiredOk() (*bool, bool)`

GetIsJoinApprovalRequiredOk returns a tuple with the IsJoinApprovalRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsJoinApprovalRequired

`func (o *UserMyGroupItem) SetIsJoinApprovalRequired(v bool)`

SetIsJoinApprovalRequired sets IsJoinApprovalRequired field to given value.

### HasIsJoinApprovalRequired

`func (o *UserMyGroupItem) HasIsJoinApprovalRequired() bool`

HasIsJoinApprovalRequired returns a boolean if a field has been set.

### GetDefaultMembershipApprovalMode

`func (o *UserMyGroupItem) GetDefaultMembershipApprovalMode() string`

GetDefaultMembershipApprovalMode returns the DefaultMembershipApprovalMode field if non-nil, zero value otherwise.

### GetDefaultMembershipApprovalModeOk

`func (o *UserMyGroupItem) GetDefaultMembershipApprovalModeOk() (*string, bool)`

GetDefaultMembershipApprovalModeOk returns a tuple with the DefaultMembershipApprovalMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultMembershipApprovalMode

`func (o *UserMyGroupItem) SetDefaultMembershipApprovalMode(v string)`

SetDefaultMembershipApprovalMode sets DefaultMembershipApprovalMode field to given value.

### HasDefaultMembershipApprovalMode

`func (o *UserMyGroupItem) HasDefaultMembershipApprovalMode() bool`

HasDefaultMembershipApprovalMode returns a boolean if a field has been set.

### GetIsParent

`func (o *UserMyGroupItem) GetIsParent() bool`

GetIsParent returns the IsParent field if non-nil, zero value otherwise.

### GetIsParentOk

`func (o *UserMyGroupItem) GetIsParentOk() (*bool, bool)`

GetIsParentOk returns a tuple with the IsParent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsParent

`func (o *UserMyGroupItem) SetIsParent(v bool)`

SetIsParent sets IsParent field to given value.

### HasIsParent

`func (o *UserMyGroupItem) HasIsParent() bool`

HasIsParent returns a boolean if a field has been set.

### GetLinkedParentJID

`func (o *UserMyGroupItem) GetLinkedParentJID() string`

GetLinkedParentJID returns the LinkedParentJID field if non-nil, zero value otherwise.

### GetLinkedParentJIDOk

`func (o *UserMyGroupItem) GetLinkedParentJIDOk() (*string, bool)`

GetLinkedParentJIDOk returns a tuple with the LinkedParentJID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkedParentJID

`func (o *UserMyGroupItem) SetLinkedParentJID(v string)`

SetLinkedParentJID sets LinkedParentJID field to given value.

### HasLinkedParentJID

`func (o *UserMyGroupItem) HasLinkedParentJID() bool`

HasLinkedParentJID returns a boolean if a field has been set.

### GetIsDefaultSubGroup

`func (o *UserMyGroupItem) GetIsDefaultSubGroup() bool`

GetIsDefaultSubGroup returns the IsDefaultSubGroup field if non-nil, zero value otherwise.

### GetIsDefaultSubGroupOk

`func (o *UserMyGroupItem) GetIsDefaultSubGroupOk() (*bool, bool)`

GetIsDefaultSubGroupOk returns a tuple with the IsDefaultSubGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultSubGroup

`func (o *UserMyGroupItem) SetIsDefaultSubGroup(v bool)`

SetIsDefaultSubGroup sets IsDefaultSubGroup field to given value.

### HasIsDefaultSubGroup

`func (o *UserMyGroupItem) HasIsDefaultSubGroup() bool`

HasIsDefaultSubGroup returns a boolean if a field has been set.

### GetTopic

`func (o *UserMyGroupItem) GetTopic() string`

GetTopic returns the Topic field if non-nil, zero value otherwise.

### GetTopicOk

`func (o *UserMyGroupItem) GetTopicOk() (*string, bool)`

GetTopicOk returns a tuple with the Topic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopic

`func (o *UserMyGroupItem) SetTopic(v string)`

SetTopic sets Topic field to given value.

### HasTopic

`func (o *UserMyGroupItem) HasTopic() bool`

HasTopic returns a boolean if a field has been set.

### GetTopicID

`func (o *UserMyGroupItem) GetTopicID() string`

GetTopicID returns the TopicID field if non-nil, zero value otherwise.

### GetTopicIDOk

`func (o *UserMyGroupItem) GetTopicIDOk() (*string, bool)`

GetTopicIDOk returns a tuple with the TopicID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicID

`func (o *UserMyGroupItem) SetTopicID(v string)`

SetTopicID sets TopicID field to given value.

### HasTopicID

`func (o *UserMyGroupItem) HasTopicID() bool`

HasTopicID returns a boolean if a field has been set.

### GetTopicDeleted

`func (o *UserMyGroupItem) GetTopicDeleted() bool`

GetTopicDeleted returns the TopicDeleted field if non-nil, zero value otherwise.

### GetTopicDeletedOk

`func (o *UserMyGroupItem) GetTopicDeletedOk() (*bool, bool)`

GetTopicDeletedOk returns a tuple with the TopicDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicDeleted

`func (o *UserMyGroupItem) SetTopicDeleted(v bool)`

SetTopicDeleted sets TopicDeleted field to given value.

### HasTopicDeleted

`func (o *UserMyGroupItem) HasTopicDeleted() bool`

HasTopicDeleted returns a boolean if a field has been set.

### GetTopicSetAt

`func (o *UserMyGroupItem) GetTopicSetAt() time.Time`

GetTopicSetAt returns the TopicSetAt field if non-nil, zero value otherwise.

### GetTopicSetAtOk

`func (o *UserMyGroupItem) GetTopicSetAtOk() (*time.Time, bool)`

GetTopicSetAtOk returns a tuple with the TopicSetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicSetAt

`func (o *UserMyGroupItem) SetTopicSetAt(v time.Time)`

SetTopicSetAt sets TopicSetAt field to given value.

### HasTopicSetAt

`func (o *UserMyGroupItem) HasTopicSetAt() bool`

HasTopicSetAt returns a boolean if a field has been set.

### GetTopicSetBy

`func (o *UserMyGroupItem) GetTopicSetBy() string`

GetTopicSetBy returns the TopicSetBy field if non-nil, zero value otherwise.

### GetTopicSetByOk

`func (o *UserMyGroupItem) GetTopicSetByOk() (*string, bool)`

GetTopicSetByOk returns a tuple with the TopicSetBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicSetBy

`func (o *UserMyGroupItem) SetTopicSetBy(v string)`

SetTopicSetBy sets TopicSetBy field to given value.

### HasTopicSetBy

`func (o *UserMyGroupItem) HasTopicSetBy() bool`

HasTopicSetBy returns a boolean if a field has been set.

### GetTopicSetByPN

`func (o *UserMyGroupItem) GetTopicSetByPN() string`

GetTopicSetByPN returns the TopicSetByPN field if non-nil, zero value otherwise.

### GetTopicSetByPNOk

`func (o *UserMyGroupItem) GetTopicSetByPNOk() (*string, bool)`

GetTopicSetByPNOk returns a tuple with the TopicSetByPN field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopicSetByPN

`func (o *UserMyGroupItem) SetTopicSetByPN(v string)`

SetTopicSetByPN sets TopicSetByPN field to given value.

### HasTopicSetByPN

`func (o *UserMyGroupItem) HasTopicSetByPN() bool`

HasTopicSetByPN returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


