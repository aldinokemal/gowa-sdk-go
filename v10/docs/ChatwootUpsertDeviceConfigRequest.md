# ChatwootUpsertDeviceConfigRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChatwootUrl** | **string** |  | 
**AccountId** | **int32** |  | 
**InboxId** | Pointer to **int32** | Required unless &#x60;auto_create&#x60; is true. | [optional] 
**AutoCreate** | Pointer to **bool** | Find or create this device&#39;s API-channel inbox when &#x60;inbox_id&#x60; is omitted. A config already bound on the same server and account keeps its inbox.  | [optional] [default to false]
**InboxName** | Pointer to **string** | Name for an inbox created by &#x60;auto_create&#x60;. Defaults to &#x60;WhatsApp &lt;number&gt;&#x60;. | [optional] 
**ApiToken** | Pointer to **string** | Required on create and when provisioning on a different server. Otherwise an empty or masked value keeps the stored token. Creating an inbox and reading its signing secret require administrator access.  | [optional] 
**WebhookSecret** | Pointer to **string** | Webhook secret of this inbox&#39;s API channel. When set it protects every webhook routed to this device (on &#x60;/chatwoot/webhook/{device_id}&#x60; and on the shared &#x60;/chatwoot/webhook&#x60;) instead of CHATWOOT_WEBHOOK_SECRET. Omit to keep an existing binding&#39;s secret or use the resolved inbox secret during automatic setup. If Chatwoot omits that secret, supply it explicitly or the save fails with CHATWOOT_UNAUTHORIZED. An empty string clears the device secret and requires a configured global secret during automatic setup. Never returned by the API.  | [optional] 
**SignMsg** | Pointer to **NullableBool** | Prefix agent replies sent from this device with the agent&#39;s name. Replaces CHATWOOT_SIGN_MSG. Omitted keeps the stored value; null goes back to the global setting. | [optional] 
**SignDelimiter** | Pointer to **NullableString** | Text between the agent&#39;s name and the reply; a literal &#x60;\\n&#x60; is a line break. Replaces CHATWOOT_SIGN_DELIMITER. Omitted keeps the stored value; null goes back to the global setting. | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] [default to true]

## Methods

### NewChatwootUpsertDeviceConfigRequest

`func NewChatwootUpsertDeviceConfigRequest(chatwootUrl string, accountId int32, ) *ChatwootUpsertDeviceConfigRequest`

NewChatwootUpsertDeviceConfigRequest instantiates a new ChatwootUpsertDeviceConfigRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatwootUpsertDeviceConfigRequestWithDefaults

`func NewChatwootUpsertDeviceConfigRequestWithDefaults() *ChatwootUpsertDeviceConfigRequest`

NewChatwootUpsertDeviceConfigRequestWithDefaults instantiates a new ChatwootUpsertDeviceConfigRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChatwootUrl

`func (o *ChatwootUpsertDeviceConfigRequest) GetChatwootUrl() string`

GetChatwootUrl returns the ChatwootUrl field if non-nil, zero value otherwise.

### GetChatwootUrlOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetChatwootUrlOk() (*string, bool)`

GetChatwootUrlOk returns a tuple with the ChatwootUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatwootUrl

`func (o *ChatwootUpsertDeviceConfigRequest) SetChatwootUrl(v string)`

SetChatwootUrl sets ChatwootUrl field to given value.


### GetAccountId

`func (o *ChatwootUpsertDeviceConfigRequest) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ChatwootUpsertDeviceConfigRequest) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.


### GetInboxId

`func (o *ChatwootUpsertDeviceConfigRequest) GetInboxId() int32`

GetInboxId returns the InboxId field if non-nil, zero value otherwise.

### GetInboxIdOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetInboxIdOk() (*int32, bool)`

GetInboxIdOk returns a tuple with the InboxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboxId

`func (o *ChatwootUpsertDeviceConfigRequest) SetInboxId(v int32)`

SetInboxId sets InboxId field to given value.

### HasInboxId

`func (o *ChatwootUpsertDeviceConfigRequest) HasInboxId() bool`

HasInboxId returns a boolean if a field has been set.

### GetAutoCreate

`func (o *ChatwootUpsertDeviceConfigRequest) GetAutoCreate() bool`

GetAutoCreate returns the AutoCreate field if non-nil, zero value otherwise.

### GetAutoCreateOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetAutoCreateOk() (*bool, bool)`

GetAutoCreateOk returns a tuple with the AutoCreate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoCreate

`func (o *ChatwootUpsertDeviceConfigRequest) SetAutoCreate(v bool)`

SetAutoCreate sets AutoCreate field to given value.

### HasAutoCreate

`func (o *ChatwootUpsertDeviceConfigRequest) HasAutoCreate() bool`

HasAutoCreate returns a boolean if a field has been set.

### GetInboxName

`func (o *ChatwootUpsertDeviceConfigRequest) GetInboxName() string`

GetInboxName returns the InboxName field if non-nil, zero value otherwise.

### GetInboxNameOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetInboxNameOk() (*string, bool)`

GetInboxNameOk returns a tuple with the InboxName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboxName

`func (o *ChatwootUpsertDeviceConfigRequest) SetInboxName(v string)`

SetInboxName sets InboxName field to given value.

### HasInboxName

`func (o *ChatwootUpsertDeviceConfigRequest) HasInboxName() bool`

HasInboxName returns a boolean if a field has been set.

### GetApiToken

`func (o *ChatwootUpsertDeviceConfigRequest) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *ChatwootUpsertDeviceConfigRequest) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *ChatwootUpsertDeviceConfigRequest) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *ChatwootUpsertDeviceConfigRequest) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *ChatwootUpsertDeviceConfigRequest) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *ChatwootUpsertDeviceConfigRequest) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.

### GetSignMsg

`func (o *ChatwootUpsertDeviceConfigRequest) GetSignMsg() bool`

GetSignMsg returns the SignMsg field if non-nil, zero value otherwise.

### GetSignMsgOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetSignMsgOk() (*bool, bool)`

GetSignMsgOk returns a tuple with the SignMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignMsg

`func (o *ChatwootUpsertDeviceConfigRequest) SetSignMsg(v bool)`

SetSignMsg sets SignMsg field to given value.

### HasSignMsg

`func (o *ChatwootUpsertDeviceConfigRequest) HasSignMsg() bool`

HasSignMsg returns a boolean if a field has been set.

### SetSignMsgNil

`func (o *ChatwootUpsertDeviceConfigRequest) SetSignMsgNil(b bool)`

 SetSignMsgNil sets the value for SignMsg to be an explicit nil

### UnsetSignMsg
`func (o *ChatwootUpsertDeviceConfigRequest) UnsetSignMsg()`

UnsetSignMsg ensures that no value is present for SignMsg, not even an explicit nil
### GetSignDelimiter

`func (o *ChatwootUpsertDeviceConfigRequest) GetSignDelimiter() string`

GetSignDelimiter returns the SignDelimiter field if non-nil, zero value otherwise.

### GetSignDelimiterOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetSignDelimiterOk() (*string, bool)`

GetSignDelimiterOk returns a tuple with the SignDelimiter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignDelimiter

`func (o *ChatwootUpsertDeviceConfigRequest) SetSignDelimiter(v string)`

SetSignDelimiter sets SignDelimiter field to given value.

### HasSignDelimiter

`func (o *ChatwootUpsertDeviceConfigRequest) HasSignDelimiter() bool`

HasSignDelimiter returns a boolean if a field has been set.

### SetSignDelimiterNil

`func (o *ChatwootUpsertDeviceConfigRequest) SetSignDelimiterNil(b bool)`

 SetSignDelimiterNil sets the value for SignDelimiter to be an explicit nil

### UnsetSignDelimiter
`func (o *ChatwootUpsertDeviceConfigRequest) UnsetSignDelimiter()`

UnsetSignDelimiter ensures that no value is present for SignDelimiter, not even an explicit nil
### GetEnabled

`func (o *ChatwootUpsertDeviceConfigRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ChatwootUpsertDeviceConfigRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ChatwootUpsertDeviceConfigRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ChatwootUpsertDeviceConfigRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


