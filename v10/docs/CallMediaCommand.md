# CallMediaCommand

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallId** | **string** |  | 
**Action** | **string** |  | 
**Consent** | Pointer to **bool** | Must be true for start_recording after everyone agrees | [optional] 

## Methods

### NewCallMediaCommand

`func NewCallMediaCommand(callId string, action string, ) *CallMediaCommand`

NewCallMediaCommand instantiates a new CallMediaCommand object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallMediaCommandWithDefaults

`func NewCallMediaCommandWithDefaults() *CallMediaCommand`

NewCallMediaCommandWithDefaults instantiates a new CallMediaCommand object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallId

`func (o *CallMediaCommand) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *CallMediaCommand) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *CallMediaCommand) SetCallId(v string)`

SetCallId sets CallId field to given value.


### GetAction

`func (o *CallMediaCommand) GetAction() string`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *CallMediaCommand) GetActionOk() (*string, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *CallMediaCommand) SetAction(v string)`

SetAction sets Action field to given value.


### GetConsent

`func (o *CallMediaCommand) GetConsent() bool`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *CallMediaCommand) GetConsentOk() (*bool, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *CallMediaCommand) SetConsent(v bool)`

SetConsent sets Consent field to given value.

### HasConsent

`func (o *CallMediaCommand) HasConsent() bool`

HasConsent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


