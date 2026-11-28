# GetDeviceWebhook200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** | The device ID | [optional] 
**WebhookUrl** | Pointer to **string** | The configured webhook URL (empty if not set) | [optional] 
**WebhookSecret** | Pointer to **string** | Secret used to sign payloads for this device webhook | [optional] 
**WebhookEvents** | Pointer to **string** | Comma-separated event whitelist for this device webhook | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** | Whether TLS verification is skipped for this device webhook | [optional] 

## Methods

### NewGetDeviceWebhook200ResponseResults

`func NewGetDeviceWebhook200ResponseResults() *GetDeviceWebhook200ResponseResults`

NewGetDeviceWebhook200ResponseResults instantiates a new GetDeviceWebhook200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDeviceWebhook200ResponseResultsWithDefaults

`func NewGetDeviceWebhook200ResponseResultsWithDefaults() *GetDeviceWebhook200ResponseResults`

NewGetDeviceWebhook200ResponseResultsWithDefaults instantiates a new GetDeviceWebhook200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *GetDeviceWebhook200ResponseResults) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *GetDeviceWebhook200ResponseResults) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *GetDeviceWebhook200ResponseResults) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *GetDeviceWebhook200ResponseResults) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *GetDeviceWebhook200ResponseResults) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *GetDeviceWebhook200ResponseResults) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *GetDeviceWebhook200ResponseResults) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *GetDeviceWebhook200ResponseResults) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *GetDeviceWebhook200ResponseResults) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *GetDeviceWebhook200ResponseResults) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *GetDeviceWebhook200ResponseResults) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *GetDeviceWebhook200ResponseResults) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *GetDeviceWebhook200ResponseResults) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


