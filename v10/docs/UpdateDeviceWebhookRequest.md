# UpdateDeviceWebhookRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**WebhookUrl** | Pointer to **string** | Custom webhook URL for this device, or several http(s) URLs separated by commas. Set to empty string to clear. | [optional] 
**WebhookSecret** | Pointer to **string** | Optional secret used to sign payloads for this device webhook. | [optional] 
**WebhookEvents** | Pointer to **string** | Optional comma-separated event whitelist for this device webhook. An empty value inherits the global event filter. An empty global filter allows all events except device.qr, which is sent only when listed. | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** | Optional. Skip TLS certificate verification for this device webhook. | [optional] 
**WebhookHeaders** | Pointer to **map[string]string** | Extra headers sent to this device&#39;s webhook URLs only. Content-Type, Content-Length, Host, Transfer-Encoding, Connection, X-Hub-Signature-256 and X-Webhook-* are refused. | [optional] 

## Methods

### NewUpdateDeviceWebhookRequest

`func NewUpdateDeviceWebhookRequest() *UpdateDeviceWebhookRequest`

NewUpdateDeviceWebhookRequest instantiates a new UpdateDeviceWebhookRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateDeviceWebhookRequestWithDefaults

`func NewUpdateDeviceWebhookRequestWithDefaults() *UpdateDeviceWebhookRequest`

NewUpdateDeviceWebhookRequestWithDefaults instantiates a new UpdateDeviceWebhookRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWebhookUrl

`func (o *UpdateDeviceWebhookRequest) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *UpdateDeviceWebhookRequest) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *UpdateDeviceWebhookRequest) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *UpdateDeviceWebhookRequest) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *UpdateDeviceWebhookRequest) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *UpdateDeviceWebhookRequest) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *UpdateDeviceWebhookRequest) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *UpdateDeviceWebhookRequest) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *UpdateDeviceWebhookRequest) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *UpdateDeviceWebhookRequest) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *UpdateDeviceWebhookRequest) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *UpdateDeviceWebhookRequest) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhookRequest) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *UpdateDeviceWebhookRequest) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhookRequest) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhookRequest) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.

### GetWebhookHeaders

`func (o *UpdateDeviceWebhookRequest) GetWebhookHeaders() map[string]string`

GetWebhookHeaders returns the WebhookHeaders field if non-nil, zero value otherwise.

### GetWebhookHeadersOk

`func (o *UpdateDeviceWebhookRequest) GetWebhookHeadersOk() (*map[string]string, bool)`

GetWebhookHeadersOk returns a tuple with the WebhookHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookHeaders

`func (o *UpdateDeviceWebhookRequest) SetWebhookHeaders(v map[string]string)`

SetWebhookHeaders sets WebhookHeaders field to given value.

### HasWebhookHeaders

`func (o *UpdateDeviceWebhookRequest) HasWebhookHeaders() bool`

HasWebhookHeaders returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


