# ChatwootUpsertDeviceConfigRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChatwootUrl** | **string** |  | 
**AccountId** | **int32** |  | 
**InboxId** | **int32** |  | 
**ApiToken** | Pointer to **string** | Chatwoot agent/bot API token. Required on create; empty (or the masked value) keeps the stored token on update. | [optional] 
**WebhookSecret** | Pointer to **string** | Webhook secret of this inbox&#39;s API channel. When set it protects every webhook routed to this device (on &#x60;/chatwoot/webhook/{device_id}&#x60; and on the shared &#x60;/chatwoot/webhook&#x60;) instead of CHATWOOT_WEBHOOK_SECRET. Omit to keep the stored value; send an empty string to remove it. Never returned by the API.  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] [default to true]

## Methods

### NewChatwootUpsertDeviceConfigRequest

`func NewChatwootUpsertDeviceConfigRequest(chatwootUrl string, accountId int32, inboxId int32, ) *ChatwootUpsertDeviceConfigRequest`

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


