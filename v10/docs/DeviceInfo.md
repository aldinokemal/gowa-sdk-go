# DeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**State** | Pointer to **string** |  | [optional] 
**Jid** | Pointer to **string** |  | [optional] 
**SenderRef** | Pointer to **string** | Opaque reference to the confirmed sending account in this slot. Matches the full Blast preview and survives restarts. Omitted when the sender is unconfirmed. Deleting the slot invalidates the reference.  | [optional] 
**ApiKeyScopes** | Pointer to **[]string** |  | [optional] 
**CreatedAt** | Pointer to **time.Time** | Slot creation time, preserved across server restarts. | [optional] 

## Methods

### NewDeviceInfo

`func NewDeviceInfo() *DeviceInfo`

NewDeviceInfo instantiates a new DeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceInfoWithDefaults

`func NewDeviceInfoWithDefaults() *DeviceInfo`

NewDeviceInfoWithDefaults instantiates a new DeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeviceInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeviceInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeviceInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DeviceInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *DeviceInfo) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *DeviceInfo) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *DeviceInfo) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *DeviceInfo) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetDisplayName

`func (o *DeviceInfo) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *DeviceInfo) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *DeviceInfo) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *DeviceInfo) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetState

`func (o *DeviceInfo) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *DeviceInfo) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *DeviceInfo) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *DeviceInfo) HasState() bool`

HasState returns a boolean if a field has been set.

### GetJid

`func (o *DeviceInfo) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *DeviceInfo) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *DeviceInfo) SetJid(v string)`

SetJid sets Jid field to given value.

### HasJid

`func (o *DeviceInfo) HasJid() bool`

HasJid returns a boolean if a field has been set.

### GetSenderRef

`func (o *DeviceInfo) GetSenderRef() string`

GetSenderRef returns the SenderRef field if non-nil, zero value otherwise.

### GetSenderRefOk

`func (o *DeviceInfo) GetSenderRefOk() (*string, bool)`

GetSenderRefOk returns a tuple with the SenderRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderRef

`func (o *DeviceInfo) SetSenderRef(v string)`

SetSenderRef sets SenderRef field to given value.

### HasSenderRef

`func (o *DeviceInfo) HasSenderRef() bool`

HasSenderRef returns a boolean if a field has been set.

### GetApiKeyScopes

`func (o *DeviceInfo) GetApiKeyScopes() []string`

GetApiKeyScopes returns the ApiKeyScopes field if non-nil, zero value otherwise.

### GetApiKeyScopesOk

`func (o *DeviceInfo) GetApiKeyScopesOk() (*[]string, bool)`

GetApiKeyScopesOk returns a tuple with the ApiKeyScopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKeyScopes

`func (o *DeviceInfo) SetApiKeyScopes(v []string)`

SetApiKeyScopes sets ApiKeyScopes field to given value.

### HasApiKeyScopes

`func (o *DeviceInfo) HasApiKeyScopes() bool`

HasApiKeyScopes returns a boolean if a field has been set.

### GetCreatedAt

`func (o *DeviceInfo) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DeviceInfo) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DeviceInfo) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DeviceInfo) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


