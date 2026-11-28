# WebAuthnAssertion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**RawId** | **string** |  | 
**Type** | **string** |  | 
**Response** | [**WebAuthnAssertionResponse**](WebAuthnAssertionResponse.md) |  | 

## Methods

### NewWebAuthnAssertion

`func NewWebAuthnAssertion(id string, rawId string, type_ string, response WebAuthnAssertionResponse, ) *WebAuthnAssertion`

NewWebAuthnAssertion instantiates a new WebAuthnAssertion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebAuthnAssertionWithDefaults

`func NewWebAuthnAssertionWithDefaults() *WebAuthnAssertion`

NewWebAuthnAssertionWithDefaults instantiates a new WebAuthnAssertion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WebAuthnAssertion) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WebAuthnAssertion) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WebAuthnAssertion) SetId(v string)`

SetId sets Id field to given value.


### GetRawId

`func (o *WebAuthnAssertion) GetRawId() string`

GetRawId returns the RawId field if non-nil, zero value otherwise.

### GetRawIdOk

`func (o *WebAuthnAssertion) GetRawIdOk() (*string, bool)`

GetRawIdOk returns a tuple with the RawId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRawId

`func (o *WebAuthnAssertion) SetRawId(v string)`

SetRawId sets RawId field to given value.


### GetType

`func (o *WebAuthnAssertion) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WebAuthnAssertion) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WebAuthnAssertion) SetType(v string)`

SetType sets Type field to given value.


### GetResponse

`func (o *WebAuthnAssertion) GetResponse() WebAuthnAssertionResponse`

GetResponse returns the Response field if non-nil, zero value otherwise.

### GetResponseOk

`func (o *WebAuthnAssertion) GetResponseOk() (*WebAuthnAssertionResponse, bool)`

GetResponseOk returns a tuple with the Response field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponse

`func (o *WebAuthnAssertion) SetResponse(v WebAuthnAssertionResponse)`

SetResponse sets Response field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


