# GroupParticipantRequestItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jid** | Pointer to **string** | Requester&#39;s JID; often &#x60;@lid&#x60; until a phone mapping exists locally. | [optional] 
**PhoneNumber** | Pointer to **string** | Digits from the resolved &#x60;@s.whatsapp.net&#x60; JID when LID→PN mapping is available. Empty when only &#x60;@lid&#x60; is known — the LID user part is not a phone number and must not be shown here.  | [optional] 
**DisplayName** | Pointer to **string** | From saved contact, verified business name, or WhatsApp-supplied display (may be omitted when empty). | [optional] 
**RequestedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewGroupParticipantRequestItem

`func NewGroupParticipantRequestItem() *GroupParticipantRequestItem`

NewGroupParticipantRequestItem instantiates a new GroupParticipantRequestItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupParticipantRequestItemWithDefaults

`func NewGroupParticipantRequestItemWithDefaults() *GroupParticipantRequestItem`

NewGroupParticipantRequestItemWithDefaults instantiates a new GroupParticipantRequestItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJid

`func (o *GroupParticipantRequestItem) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *GroupParticipantRequestItem) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *GroupParticipantRequestItem) SetJid(v string)`

SetJid sets Jid field to given value.

### HasJid

`func (o *GroupParticipantRequestItem) HasJid() bool`

HasJid returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *GroupParticipantRequestItem) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *GroupParticipantRequestItem) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *GroupParticipantRequestItem) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *GroupParticipantRequestItem) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetDisplayName

`func (o *GroupParticipantRequestItem) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *GroupParticipantRequestItem) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *GroupParticipantRequestItem) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *GroupParticipantRequestItem) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetRequestedAt

`func (o *GroupParticipantRequestItem) GetRequestedAt() time.Time`

GetRequestedAt returns the RequestedAt field if non-nil, zero value otherwise.

### GetRequestedAtOk

`func (o *GroupParticipantRequestItem) GetRequestedAtOk() (*time.Time, bool)`

GetRequestedAtOk returns a tuple with the RequestedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestedAt

`func (o *GroupParticipantRequestItem) SetRequestedAt(v time.Time)`

SetRequestedAt sets RequestedAt field to given value.

### HasRequestedAt

`func (o *GroupParticipantRequestItem) HasRequestedAt() bool`

HasRequestedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


