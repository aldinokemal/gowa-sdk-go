# AddDeviceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** | Optional custom device ID. If not provided, one will be generated. | [optional] 
**WebhookUrl** | Pointer to **string** | Optional device-specific webhook URL, or several http(s) URLs separated by commas. If set, events for this device will be sent here instead of the global webhook. | [optional] 
**WebhookSecret** | Pointer to **string** | Optional secret used to sign device-specific webhook payloads (HMAC). | [optional] 
**WebhookEvents** | Pointer to **string** | Optional comma-separated list of event names to forward to the device-specific webhook. An empty value inherits the global event filter. An empty global filter allows all events except device.qr, which is sent only when listed. | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** | Optional. Skip TLS certificate verification when delivering to the device-specific webhook. | [optional] 
**WebhookHeaders** | Pointer to **map[string]string** | Extra headers sent to this device&#39;s webhook URLs only. Content-Type, Content-Length, Host, Transfer-Encoding, Connection, X-Hub-Signature-256 and X-Webhook-* are refused. | [optional] 
**ProxyUrl** | Pointer to **string** | Optional outbound proxy for this device&#39;s WhatsApp connection (socks5, http or https). Empty uses WHATSAPP_PROXY. The response masks credentials. | [optional] 

## Methods

### NewAddDeviceRequest

`func NewAddDeviceRequest() *AddDeviceRequest`

NewAddDeviceRequest instantiates a new AddDeviceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddDeviceRequestWithDefaults

`func NewAddDeviceRequestWithDefaults() *AddDeviceRequest`

NewAddDeviceRequestWithDefaults instantiates a new AddDeviceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *AddDeviceRequest) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *AddDeviceRequest) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *AddDeviceRequest) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *AddDeviceRequest) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *AddDeviceRequest) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *AddDeviceRequest) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *AddDeviceRequest) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *AddDeviceRequest) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *AddDeviceRequest) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *AddDeviceRequest) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *AddDeviceRequest) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *AddDeviceRequest) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *AddDeviceRequest) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *AddDeviceRequest) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *AddDeviceRequest) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *AddDeviceRequest) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *AddDeviceRequest) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *AddDeviceRequest) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *AddDeviceRequest) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *AddDeviceRequest) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.

### GetWebhookHeaders

`func (o *AddDeviceRequest) GetWebhookHeaders() map[string]string`

GetWebhookHeaders returns the WebhookHeaders field if non-nil, zero value otherwise.

### GetWebhookHeadersOk

`func (o *AddDeviceRequest) GetWebhookHeadersOk() (*map[string]string, bool)`

GetWebhookHeadersOk returns a tuple with the WebhookHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookHeaders

`func (o *AddDeviceRequest) SetWebhookHeaders(v map[string]string)`

SetWebhookHeaders sets WebhookHeaders field to given value.

### HasWebhookHeaders

`func (o *AddDeviceRequest) HasWebhookHeaders() bool`

HasWebhookHeaders returns a boolean if a field has been set.

### GetProxyUrl

`func (o *AddDeviceRequest) GetProxyUrl() string`

GetProxyUrl returns the ProxyUrl field if non-nil, zero value otherwise.

### GetProxyUrlOk

`func (o *AddDeviceRequest) GetProxyUrlOk() (*string, bool)`

GetProxyUrlOk returns a tuple with the ProxyUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyUrl

`func (o *AddDeviceRequest) SetProxyUrl(v string)`

SetProxyUrl sets ProxyUrl field to given value.

### HasProxyUrl

`func (o *AddDeviceRequest) HasProxyUrl() bool`

HasProxyUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


