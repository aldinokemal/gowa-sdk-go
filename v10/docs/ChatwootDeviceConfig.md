# ChatwootDeviceConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** |  | [optional] 
**DeviceJid** | Pointer to **string** | WhatsApp JID of the device; stamped automatically at login (empty before pairing) | [optional] 
**ChatwootUrl** | Pointer to **string** |  | [optional] 
**AccountId** | Pointer to **int32** |  | [optional] 
**InboxId** | Pointer to **int32** |  | [optional] 
**ApiToken** | Pointer to **string** | An empty token stays empty. A set token is masked as **** with a four-character suffix for tokens longer than four characters. | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**WebhookUrl** | Pointer to **string** | URL to set on this device&#39;s Chatwoot inbox so agent replies route back to this device | [optional] 
**WebhookSecretSet** | Pointer to **bool** | Whether this device has its own webhook secret (the secret itself is never returned) | [optional] 
**SignMsg** | Pointer to **NullableBool** | This device&#39;s agent signature setting, or null while CHATWOOT_SIGN_MSG applies | [optional] 
**SignDelimiter** | Pointer to **NullableString** | This device&#39;s signature delimiter, or null while CHATWOOT_SIGN_DELIMITER applies | [optional] 
**InboxCreated** | Pointer to **bool** | Only on a PUT with &#x60;auto_create&#x60; that resolved the inbox; true when a new inbox was created | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewChatwootDeviceConfig

`func NewChatwootDeviceConfig() *ChatwootDeviceConfig`

NewChatwootDeviceConfig instantiates a new ChatwootDeviceConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatwootDeviceConfigWithDefaults

`func NewChatwootDeviceConfigWithDefaults() *ChatwootDeviceConfig`

NewChatwootDeviceConfigWithDefaults instantiates a new ChatwootDeviceConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *ChatwootDeviceConfig) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *ChatwootDeviceConfig) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *ChatwootDeviceConfig) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *ChatwootDeviceConfig) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetDeviceJid

`func (o *ChatwootDeviceConfig) GetDeviceJid() string`

GetDeviceJid returns the DeviceJid field if non-nil, zero value otherwise.

### GetDeviceJidOk

`func (o *ChatwootDeviceConfig) GetDeviceJidOk() (*string, bool)`

GetDeviceJidOk returns a tuple with the DeviceJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceJid

`func (o *ChatwootDeviceConfig) SetDeviceJid(v string)`

SetDeviceJid sets DeviceJid field to given value.

### HasDeviceJid

`func (o *ChatwootDeviceConfig) HasDeviceJid() bool`

HasDeviceJid returns a boolean if a field has been set.

### GetChatwootUrl

`func (o *ChatwootDeviceConfig) GetChatwootUrl() string`

GetChatwootUrl returns the ChatwootUrl field if non-nil, zero value otherwise.

### GetChatwootUrlOk

`func (o *ChatwootDeviceConfig) GetChatwootUrlOk() (*string, bool)`

GetChatwootUrlOk returns a tuple with the ChatwootUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatwootUrl

`func (o *ChatwootDeviceConfig) SetChatwootUrl(v string)`

SetChatwootUrl sets ChatwootUrl field to given value.

### HasChatwootUrl

`func (o *ChatwootDeviceConfig) HasChatwootUrl() bool`

HasChatwootUrl returns a boolean if a field has been set.

### GetAccountId

`func (o *ChatwootDeviceConfig) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ChatwootDeviceConfig) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ChatwootDeviceConfig) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *ChatwootDeviceConfig) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetInboxId

`func (o *ChatwootDeviceConfig) GetInboxId() int32`

GetInboxId returns the InboxId field if non-nil, zero value otherwise.

### GetInboxIdOk

`func (o *ChatwootDeviceConfig) GetInboxIdOk() (*int32, bool)`

GetInboxIdOk returns a tuple with the InboxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboxId

`func (o *ChatwootDeviceConfig) SetInboxId(v int32)`

SetInboxId sets InboxId field to given value.

### HasInboxId

`func (o *ChatwootDeviceConfig) HasInboxId() bool`

HasInboxId returns a boolean if a field has been set.

### GetApiToken

`func (o *ChatwootDeviceConfig) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *ChatwootDeviceConfig) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *ChatwootDeviceConfig) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *ChatwootDeviceConfig) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### GetEnabled

`func (o *ChatwootDeviceConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ChatwootDeviceConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ChatwootDeviceConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ChatwootDeviceConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *ChatwootDeviceConfig) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *ChatwootDeviceConfig) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *ChatwootDeviceConfig) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *ChatwootDeviceConfig) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecretSet

`func (o *ChatwootDeviceConfig) GetWebhookSecretSet() bool`

GetWebhookSecretSet returns the WebhookSecretSet field if non-nil, zero value otherwise.

### GetWebhookSecretSetOk

`func (o *ChatwootDeviceConfig) GetWebhookSecretSetOk() (*bool, bool)`

GetWebhookSecretSetOk returns a tuple with the WebhookSecretSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecretSet

`func (o *ChatwootDeviceConfig) SetWebhookSecretSet(v bool)`

SetWebhookSecretSet sets WebhookSecretSet field to given value.

### HasWebhookSecretSet

`func (o *ChatwootDeviceConfig) HasWebhookSecretSet() bool`

HasWebhookSecretSet returns a boolean if a field has been set.

### GetSignMsg

`func (o *ChatwootDeviceConfig) GetSignMsg() bool`

GetSignMsg returns the SignMsg field if non-nil, zero value otherwise.

### GetSignMsgOk

`func (o *ChatwootDeviceConfig) GetSignMsgOk() (*bool, bool)`

GetSignMsgOk returns a tuple with the SignMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignMsg

`func (o *ChatwootDeviceConfig) SetSignMsg(v bool)`

SetSignMsg sets SignMsg field to given value.

### HasSignMsg

`func (o *ChatwootDeviceConfig) HasSignMsg() bool`

HasSignMsg returns a boolean if a field has been set.

### SetSignMsgNil

`func (o *ChatwootDeviceConfig) SetSignMsgNil(b bool)`

 SetSignMsgNil sets the value for SignMsg to be an explicit nil

### UnsetSignMsg
`func (o *ChatwootDeviceConfig) UnsetSignMsg()`

UnsetSignMsg ensures that no value is present for SignMsg, not even an explicit nil
### GetSignDelimiter

`func (o *ChatwootDeviceConfig) GetSignDelimiter() string`

GetSignDelimiter returns the SignDelimiter field if non-nil, zero value otherwise.

### GetSignDelimiterOk

`func (o *ChatwootDeviceConfig) GetSignDelimiterOk() (*string, bool)`

GetSignDelimiterOk returns a tuple with the SignDelimiter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignDelimiter

`func (o *ChatwootDeviceConfig) SetSignDelimiter(v string)`

SetSignDelimiter sets SignDelimiter field to given value.

### HasSignDelimiter

`func (o *ChatwootDeviceConfig) HasSignDelimiter() bool`

HasSignDelimiter returns a boolean if a field has been set.

### SetSignDelimiterNil

`func (o *ChatwootDeviceConfig) SetSignDelimiterNil(b bool)`

 SetSignDelimiterNil sets the value for SignDelimiter to be an explicit nil

### UnsetSignDelimiter
`func (o *ChatwootDeviceConfig) UnsetSignDelimiter()`

UnsetSignDelimiter ensures that no value is present for SignDelimiter, not even an explicit nil
### GetInboxCreated

`func (o *ChatwootDeviceConfig) GetInboxCreated() bool`

GetInboxCreated returns the InboxCreated field if non-nil, zero value otherwise.

### GetInboxCreatedOk

`func (o *ChatwootDeviceConfig) GetInboxCreatedOk() (*bool, bool)`

GetInboxCreatedOk returns a tuple with the InboxCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboxCreated

`func (o *ChatwootDeviceConfig) SetInboxCreated(v bool)`

SetInboxCreated sets InboxCreated field to given value.

### HasInboxCreated

`func (o *ChatwootDeviceConfig) HasInboxCreated() bool`

HasInboxCreated returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ChatwootDeviceConfig) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ChatwootDeviceConfig) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ChatwootDeviceConfig) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ChatwootDeviceConfig) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ChatwootDeviceConfig) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ChatwootDeviceConfig) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ChatwootDeviceConfig) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ChatwootDeviceConfig) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


