# UserChangePrivacyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Setting** | **string** | Field of the privacy settings response to change. | 
**Value** | **string** | Allowed values per setting: group_add, last_seen, status and profile accept all, contacts, contact_blacklist or none; read_receipts all or none; online all or match_last_seen; call_add all or known; messages all or contacts; defense on_standard or off; stickers contacts, contact_allowlist or none.  | 

## Methods

### NewUserChangePrivacyRequest

`func NewUserChangePrivacyRequest(setting string, value string, ) *UserChangePrivacyRequest`

NewUserChangePrivacyRequest instantiates a new UserChangePrivacyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserChangePrivacyRequestWithDefaults

`func NewUserChangePrivacyRequestWithDefaults() *UserChangePrivacyRequest`

NewUserChangePrivacyRequestWithDefaults instantiates a new UserChangePrivacyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSetting

`func (o *UserChangePrivacyRequest) GetSetting() string`

GetSetting returns the Setting field if non-nil, zero value otherwise.

### GetSettingOk

`func (o *UserChangePrivacyRequest) GetSettingOk() (*string, bool)`

GetSettingOk returns a tuple with the Setting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetting

`func (o *UserChangePrivacyRequest) SetSetting(v string)`

SetSetting sets Setting field to given value.


### GetValue

`func (o *UserChangePrivacyRequest) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *UserChangePrivacyRequest) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *UserChangePrivacyRequest) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


