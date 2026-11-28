# UpdateDeviceWebhook200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** | The device ID | [optional] 
**WebhookUrl** | Pointer to **string** | The configured webhook URL | [optional] 
**WebhookSecret** | Pointer to **string** | Secret used to sign payloads for this device webhook | [optional] 
**WebhookEvents** | Pointer to **string** | Comma-separated event whitelist for this device webhook | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** | Whether TLS verification is skipped for this device webhook | [optional] 

## Methods

### NewUpdateDeviceWebhook200ResponseResults

`func NewUpdateDeviceWebhook200ResponseResults() *UpdateDeviceWebhook200ResponseResults`

NewUpdateDeviceWebhook200ResponseResults instantiates a new UpdateDeviceWebhook200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateDeviceWebhook200ResponseResultsWithDefaults

`func NewUpdateDeviceWebhook200ResponseResultsWithDefaults() *UpdateDeviceWebhook200ResponseResults`

NewUpdateDeviceWebhook200ResponseResultsWithDefaults instantiates a new UpdateDeviceWebhook200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *UpdateDeviceWebhook200ResponseResults) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *UpdateDeviceWebhook200ResponseResults) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *UpdateDeviceWebhook200ResponseResults) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *UpdateDeviceWebhook200ResponseResults) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *UpdateDeviceWebhook200ResponseResults) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *UpdateDeviceWebhook200ResponseResults) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *UpdateDeviceWebhook200ResponseResults) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *UpdateDeviceWebhook200ResponseResults) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *UpdateDeviceWebhook200ResponseResults) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *UpdateDeviceWebhook200ResponseResults) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *UpdateDeviceWebhook200ResponseResults) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhook200ResponseResults) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *UpdateDeviceWebhook200ResponseResults) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


