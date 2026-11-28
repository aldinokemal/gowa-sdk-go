# JoinedGroupParticipant

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**JID** | Pointer to **string** | Primary ID for the member (often &#x60;@lid&#x60;). | [optional] 
**PhoneNumber** | Pointer to **string** | User JID string when known (e.g. &#x60;628...@s.whatsapp.net&#x60;); may be empty in edge cases. | [optional] 
**LID** | Pointer to **string** |  | [optional] 
**IsAdmin** | Pointer to **bool** |  | [optional] 
**IsSuperAdmin** | Pointer to **bool** |  | [optional] 
**DisplayName** | Pointer to **string** | Set for some anonymous / announcement cases; often empty. | [optional] 
**Error** | Pointer to **int32** |  | [optional] 
**AddRequest** | Pointer to **map[string]interface{}** |  | [optional] 

## Methods

### NewJoinedGroupParticipant

`func NewJoinedGroupParticipant() *JoinedGroupParticipant`

NewJoinedGroupParticipant instantiates a new JoinedGroupParticipant object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJoinedGroupParticipantWithDefaults

`func NewJoinedGroupParticipantWithDefaults() *JoinedGroupParticipant`

NewJoinedGroupParticipantWithDefaults instantiates a new JoinedGroupParticipant object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJID

`func (o *JoinedGroupParticipant) GetJID() string`

GetJID returns the JID field if non-nil, zero value otherwise.

### GetJIDOk

`func (o *JoinedGroupParticipant) GetJIDOk() (*string, bool)`

GetJIDOk returns a tuple with the JID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJID

`func (o *JoinedGroupParticipant) SetJID(v string)`

SetJID sets JID field to given value.

### HasJID

`func (o *JoinedGroupParticipant) HasJID() bool`

HasJID returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *JoinedGroupParticipant) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *JoinedGroupParticipant) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *JoinedGroupParticipant) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *JoinedGroupParticipant) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetLID

`func (o *JoinedGroupParticipant) GetLID() string`

GetLID returns the LID field if non-nil, zero value otherwise.

### GetLIDOk

`func (o *JoinedGroupParticipant) GetLIDOk() (*string, bool)`

GetLIDOk returns a tuple with the LID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLID

`func (o *JoinedGroupParticipant) SetLID(v string)`

SetLID sets LID field to given value.

### HasLID

`func (o *JoinedGroupParticipant) HasLID() bool`

HasLID returns a boolean if a field has been set.

### GetIsAdmin

`func (o *JoinedGroupParticipant) GetIsAdmin() bool`

GetIsAdmin returns the IsAdmin field if non-nil, zero value otherwise.

### GetIsAdminOk

`func (o *JoinedGroupParticipant) GetIsAdminOk() (*bool, bool)`

GetIsAdminOk returns a tuple with the IsAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAdmin

`func (o *JoinedGroupParticipant) SetIsAdmin(v bool)`

SetIsAdmin sets IsAdmin field to given value.

### HasIsAdmin

`func (o *JoinedGroupParticipant) HasIsAdmin() bool`

HasIsAdmin returns a boolean if a field has been set.

### GetIsSuperAdmin

`func (o *JoinedGroupParticipant) GetIsSuperAdmin() bool`

GetIsSuperAdmin returns the IsSuperAdmin field if non-nil, zero value otherwise.

### GetIsSuperAdminOk

`func (o *JoinedGroupParticipant) GetIsSuperAdminOk() (*bool, bool)`

GetIsSuperAdminOk returns a tuple with the IsSuperAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSuperAdmin

`func (o *JoinedGroupParticipant) SetIsSuperAdmin(v bool)`

SetIsSuperAdmin sets IsSuperAdmin field to given value.

### HasIsSuperAdmin

`func (o *JoinedGroupParticipant) HasIsSuperAdmin() bool`

HasIsSuperAdmin returns a boolean if a field has been set.

### GetDisplayName

`func (o *JoinedGroupParticipant) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *JoinedGroupParticipant) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *JoinedGroupParticipant) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *JoinedGroupParticipant) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetError

`func (o *JoinedGroupParticipant) GetError() int32`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *JoinedGroupParticipant) GetErrorOk() (*int32, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *JoinedGroupParticipant) SetError(v int32)`

SetError sets Error field to given value.

### HasError

`func (o *JoinedGroupParticipant) HasError() bool`

HasError returns a boolean if a field has been set.

### GetAddRequest

`func (o *JoinedGroupParticipant) GetAddRequest() map[string]interface{}`

GetAddRequest returns the AddRequest field if non-nil, zero value otherwise.

### GetAddRequestOk

`func (o *JoinedGroupParticipant) GetAddRequestOk() (*map[string]interface{}, bool)`

GetAddRequestOk returns a tuple with the AddRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddRequest

`func (o *JoinedGroupParticipant) SetAddRequest(v map[string]interface{})`

SetAddRequest sets AddRequest field to given value.

### HasAddRequest

`func (o *JoinedGroupParticipant) HasAddRequest() bool`

HasAddRequest returns a boolean if a field has been set.

### SetAddRequestNil

`func (o *JoinedGroupParticipant) SetAddRequestNil(b bool)`

 SetAddRequestNil sets the value for AddRequest to be an explicit nil

### UnsetAddRequest
`func (o *JoinedGroupParticipant) UnsetAddRequest()`

UnsetAddRequest ensures that no value is present for AddRequest, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


