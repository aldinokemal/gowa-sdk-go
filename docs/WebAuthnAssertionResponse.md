# WebAuthnAssertionResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientDataJSON** | **string** |  | 
**AuthenticatorData** | **string** |  | 
**Signature** | **string** |  | 
**UserHandle** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewWebAuthnAssertionResponse

`func NewWebAuthnAssertionResponse(clientDataJSON string, authenticatorData string, signature string, ) *WebAuthnAssertionResponse`

NewWebAuthnAssertionResponse instantiates a new WebAuthnAssertionResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebAuthnAssertionResponseWithDefaults

`func NewWebAuthnAssertionResponseWithDefaults() *WebAuthnAssertionResponse`

NewWebAuthnAssertionResponseWithDefaults instantiates a new WebAuthnAssertionResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientDataJSON

`func (o *WebAuthnAssertionResponse) GetClientDataJSON() string`

GetClientDataJSON returns the ClientDataJSON field if non-nil, zero value otherwise.

### GetClientDataJSONOk

`func (o *WebAuthnAssertionResponse) GetClientDataJSONOk() (*string, bool)`

GetClientDataJSONOk returns a tuple with the ClientDataJSON field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientDataJSON

`func (o *WebAuthnAssertionResponse) SetClientDataJSON(v string)`

SetClientDataJSON sets ClientDataJSON field to given value.


### GetAuthenticatorData

`func (o *WebAuthnAssertionResponse) GetAuthenticatorData() string`

GetAuthenticatorData returns the AuthenticatorData field if non-nil, zero value otherwise.

### GetAuthenticatorDataOk

`func (o *WebAuthnAssertionResponse) GetAuthenticatorDataOk() (*string, bool)`

GetAuthenticatorDataOk returns a tuple with the AuthenticatorData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthenticatorData

`func (o *WebAuthnAssertionResponse) SetAuthenticatorData(v string)`

SetAuthenticatorData sets AuthenticatorData field to given value.


### GetSignature

`func (o *WebAuthnAssertionResponse) GetSignature() string`

GetSignature returns the Signature field if non-nil, zero value otherwise.

### GetSignatureOk

`func (o *WebAuthnAssertionResponse) GetSignatureOk() (*string, bool)`

GetSignatureOk returns a tuple with the Signature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignature

`func (o *WebAuthnAssertionResponse) SetSignature(v string)`

SetSignature sets Signature field to given value.


### GetUserHandle

`func (o *WebAuthnAssertionResponse) GetUserHandle() string`

GetUserHandle returns the UserHandle field if non-nil, zero value otherwise.

### GetUserHandleOk

`func (o *WebAuthnAssertionResponse) GetUserHandleOk() (*string, bool)`

GetUserHandleOk returns a tuple with the UserHandle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserHandle

`func (o *WebAuthnAssertionResponse) SetUserHandle(v string)`

SetUserHandle sets UserHandle field to given value.

### HasUserHandle

`func (o *WebAuthnAssertionResponse) HasUserHandle() bool`

HasUserHandle returns a boolean if a field has been set.

### SetUserHandleNil

`func (o *WebAuthnAssertionResponse) SetUserHandleNil(b bool)`

 SetUserHandleNil sets the value for UserHandle to be an explicit nil

### UnsetUserHandle
`func (o *WebAuthnAssertionResponse) UnsetUserHandle()`

UnsetUserHandle ensures that no value is present for UserHandle, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


