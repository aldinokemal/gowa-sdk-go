# DeviceAddResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**State** | Pointer to **string** |  | [optional] 
**Jid** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**WebhookUrl** | Pointer to **string** | Device-specific webhook URL echoed when provided on create | [optional] 
**ProxyUrl** | Pointer to **string** | Device proxy URL with credentials masked, when configured. | [optional] 
**WebhookSecretSet** | Pointer to **bool** | Whether a device signing secret is configured. | [optional] 
**WebhookHeadersSet** | Pointer to **bool** | Whether device-specific headers are configured. | [optional] 
**WebhookEvents** | Pointer to **string** | Device-specific event whitelist echoed when provided on create | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** | Device-specific TLS verification setting echoed when provided on create | [optional] 

## Methods

### NewDeviceAddResponseResults

`func NewDeviceAddResponseResults() *DeviceAddResponseResults`

NewDeviceAddResponseResults instantiates a new DeviceAddResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceAddResponseResultsWithDefaults

`func NewDeviceAddResponseResultsWithDefaults() *DeviceAddResponseResults`

NewDeviceAddResponseResultsWithDefaults instantiates a new DeviceAddResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeviceAddResponseResults) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeviceAddResponseResults) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeviceAddResponseResults) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DeviceAddResponseResults) HasId() bool`

HasId returns a boolean if a field has been set.

### GetDisplayName

`func (o *DeviceAddResponseResults) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *DeviceAddResponseResults) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *DeviceAddResponseResults) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *DeviceAddResponseResults) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetState

`func (o *DeviceAddResponseResults) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *DeviceAddResponseResults) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *DeviceAddResponseResults) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *DeviceAddResponseResults) HasState() bool`

HasState returns a boolean if a field has been set.

### GetJid

`func (o *DeviceAddResponseResults) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *DeviceAddResponseResults) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *DeviceAddResponseResults) SetJid(v string)`

SetJid sets Jid field to given value.

### HasJid

`func (o *DeviceAddResponseResults) HasJid() bool`

HasJid returns a boolean if a field has been set.

### GetCreatedAt

`func (o *DeviceAddResponseResults) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DeviceAddResponseResults) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DeviceAddResponseResults) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DeviceAddResponseResults) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *DeviceAddResponseResults) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *DeviceAddResponseResults) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *DeviceAddResponseResults) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *DeviceAddResponseResults) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetProxyUrl

`func (o *DeviceAddResponseResults) GetProxyUrl() string`

GetProxyUrl returns the ProxyUrl field if non-nil, zero value otherwise.

### GetProxyUrlOk

`func (o *DeviceAddResponseResults) GetProxyUrlOk() (*string, bool)`

GetProxyUrlOk returns a tuple with the ProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyUrl

`func (o *DeviceAddResponseResults) SetProxyUrl(v string)`

SetProxyUrl sets ProxyUrl field to given value.

### HasProxyUrl

`func (o *DeviceAddResponseResults) HasProxyUrl() bool`

HasProxyUrl returns a boolean if a field has been set.

### GetWebhookSecretSet

`func (o *DeviceAddResponseResults) GetWebhookSecretSet() bool`

GetWebhookSecretSet returns the WebhookSecretSet field if non-nil, zero value otherwise.

### GetWebhookSecretSetOk

`func (o *DeviceAddResponseResults) GetWebhookSecretSetOk() (*bool, bool)`

GetWebhookSecretSetOk returns a tuple with the WebhookSecretSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecretSet

`func (o *DeviceAddResponseResults) SetWebhookSecretSet(v bool)`

SetWebhookSecretSet sets WebhookSecretSet field to given value.

### HasWebhookSecretSet

`func (o *DeviceAddResponseResults) HasWebhookSecretSet() bool`

HasWebhookSecretSet returns a boolean if a field has been set.

### GetWebhookHeadersSet

`func (o *DeviceAddResponseResults) GetWebhookHeadersSet() bool`

GetWebhookHeadersSet returns the WebhookHeadersSet field if non-nil, zero value otherwise.

### GetWebhookHeadersSetOk

`func (o *DeviceAddResponseResults) GetWebhookHeadersSetOk() (*bool, bool)`

GetWebhookHeadersSetOk returns a tuple with the WebhookHeadersSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookHeadersSet

`func (o *DeviceAddResponseResults) SetWebhookHeadersSet(v bool)`

SetWebhookHeadersSet sets WebhookHeadersSet field to given value.

### HasWebhookHeadersSet

`func (o *DeviceAddResponseResults) HasWebhookHeadersSet() bool`

HasWebhookHeadersSet returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *DeviceAddResponseResults) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *DeviceAddResponseResults) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *DeviceAddResponseResults) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *DeviceAddResponseResults) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *DeviceAddResponseResults) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *DeviceAddResponseResults) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *DeviceAddResponseResults) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *DeviceAddResponseResults) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


