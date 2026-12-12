# DeviceWebhookResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceId** | Pointer to **string** |  | [optional] 
**WebhookUrl** | Pointer to **string** | Device webhook URLs separated by commas. Empty means global delivery. | [optional] 
**WebhookSecretSet** | Pointer to **bool** | Whether a device signing secret is configured. Its value is never returned. | [optional] 
**WebhookHeadersSet** | Pointer to **bool** | Whether device-specific headers are configured. Their values are never returned. | [optional] 
**WebhookEvents** | Pointer to **string** |  | [optional] 
**WebhookInsecureSkipVerify** | Pointer to **bool** |  | [optional] 

## Methods

### NewDeviceWebhookResponseResults

`func NewDeviceWebhookResponseResults() *DeviceWebhookResponseResults`

NewDeviceWebhookResponseResults instantiates a new DeviceWebhookResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceWebhookResponseResultsWithDefaults

`func NewDeviceWebhookResponseResultsWithDefaults() *DeviceWebhookResponseResults`

NewDeviceWebhookResponseResultsWithDefaults instantiates a new DeviceWebhookResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceId

`func (o *DeviceWebhookResponseResults) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *DeviceWebhookResponseResults) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *DeviceWebhookResponseResults) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *DeviceWebhookResponseResults) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetWebhookUrl

`func (o *DeviceWebhookResponseResults) GetWebhookUrl() string`

GetWebhookUrl returns the WebhookUrl field if non-nil, zero value otherwise.

### GetWebhookUrlOk

`func (o *DeviceWebhookResponseResults) GetWebhookUrlOk() (*string, bool)`

GetWebhookUrlOk returns a tuple with the WebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookUrl

`func (o *DeviceWebhookResponseResults) SetWebhookUrl(v string)`

SetWebhookUrl sets WebhookUrl field to given value.

### HasWebhookUrl

`func (o *DeviceWebhookResponseResults) HasWebhookUrl() bool`

HasWebhookUrl returns a boolean if a field has been set.

### GetWebhookSecretSet

`func (o *DeviceWebhookResponseResults) GetWebhookSecretSet() bool`

GetWebhookSecretSet returns the WebhookSecretSet field if non-nil, zero value otherwise.

### GetWebhookSecretSetOk

`func (o *DeviceWebhookResponseResults) GetWebhookSecretSetOk() (*bool, bool)`

GetWebhookSecretSetOk returns a tuple with the WebhookSecretSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecretSet

`func (o *DeviceWebhookResponseResults) SetWebhookSecretSet(v bool)`

SetWebhookSecretSet sets WebhookSecretSet field to given value.

### HasWebhookSecretSet

`func (o *DeviceWebhookResponseResults) HasWebhookSecretSet() bool`

HasWebhookSecretSet returns a boolean if a field has been set.

### GetWebhookHeadersSet

`func (o *DeviceWebhookResponseResults) GetWebhookHeadersSet() bool`

GetWebhookHeadersSet returns the WebhookHeadersSet field if non-nil, zero value otherwise.

### GetWebhookHeadersSetOk

`func (o *DeviceWebhookResponseResults) GetWebhookHeadersSetOk() (*bool, bool)`

GetWebhookHeadersSetOk returns a tuple with the WebhookHeadersSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookHeadersSet

`func (o *DeviceWebhookResponseResults) SetWebhookHeadersSet(v bool)`

SetWebhookHeadersSet sets WebhookHeadersSet field to given value.

### HasWebhookHeadersSet

`func (o *DeviceWebhookResponseResults) HasWebhookHeadersSet() bool`

HasWebhookHeadersSet returns a boolean if a field has been set.

### GetWebhookEvents

`func (o *DeviceWebhookResponseResults) GetWebhookEvents() string`

GetWebhookEvents returns the WebhookEvents field if non-nil, zero value otherwise.

### GetWebhookEventsOk

`func (o *DeviceWebhookResponseResults) GetWebhookEventsOk() (*string, bool)`

GetWebhookEventsOk returns a tuple with the WebhookEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookEvents

`func (o *DeviceWebhookResponseResults) SetWebhookEvents(v string)`

SetWebhookEvents sets WebhookEvents field to given value.

### HasWebhookEvents

`func (o *DeviceWebhookResponseResults) HasWebhookEvents() bool`

HasWebhookEvents returns a boolean if a field has been set.

### GetWebhookInsecureSkipVerify

`func (o *DeviceWebhookResponseResults) GetWebhookInsecureSkipVerify() bool`

GetWebhookInsecureSkipVerify returns the WebhookInsecureSkipVerify field if non-nil, zero value otherwise.

### GetWebhookInsecureSkipVerifyOk

`func (o *DeviceWebhookResponseResults) GetWebhookInsecureSkipVerifyOk() (*bool, bool)`

GetWebhookInsecureSkipVerifyOk returns a tuple with the WebhookInsecureSkipVerify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookInsecureSkipVerify

`func (o *DeviceWebhookResponseResults) SetWebhookInsecureSkipVerify(v bool)`

SetWebhookInsecureSkipVerify sets WebhookInsecureSkipVerify field to given value.

### HasWebhookInsecureSkipVerify

`func (o *DeviceWebhookResponseResults) HasWebhookInsecureSkipVerify() bool`

HasWebhookInsecureSkipVerify returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


