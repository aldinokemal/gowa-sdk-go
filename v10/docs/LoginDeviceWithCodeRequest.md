# LoginDeviceWithCodeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** | Phone number to pair with. Send it in the body to keep it out of access logs. | 

## Methods

### NewLoginDeviceWithCodeRequest

`func NewLoginDeviceWithCodeRequest(phone string, ) *LoginDeviceWithCodeRequest`

NewLoginDeviceWithCodeRequest instantiates a new LoginDeviceWithCodeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLoginDeviceWithCodeRequestWithDefaults

`func NewLoginDeviceWithCodeRequestWithDefaults() *LoginDeviceWithCodeRequest`

NewLoginDeviceWithCodeRequestWithDefaults instantiates a new LoginDeviceWithCodeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *LoginDeviceWithCodeRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *LoginDeviceWithCodeRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *LoginDeviceWithCodeRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


