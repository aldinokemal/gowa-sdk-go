# RejectCallRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallerJid** | **string** | JID of the caller (from webhook &#x60;payload.from&#x60;) | 
**CallId** | **string** | Unique call identifier (from webhook &#x60;payload.call_id&#x60;) | 

## Methods

### NewRejectCallRequest

`func NewRejectCallRequest(callerJid string, callId string, ) *RejectCallRequest`

NewRejectCallRequest instantiates a new RejectCallRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRejectCallRequestWithDefaults

`func NewRejectCallRequestWithDefaults() *RejectCallRequest`

NewRejectCallRequestWithDefaults instantiates a new RejectCallRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallerJid

`func (o *RejectCallRequest) GetCallerJid() string`

GetCallerJid returns the CallerJid field if non-nil, zero value otherwise.

### GetCallerJidOk

`func (o *RejectCallRequest) GetCallerJidOk() (*string, bool)`

GetCallerJidOk returns a tuple with the CallerJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallerJid

`func (o *RejectCallRequest) SetCallerJid(v string)`

SetCallerJid sets CallerJid field to given value.


### GetCallId

`func (o *RejectCallRequest) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *RejectCallRequest) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *RejectCallRequest) SetCallId(v string)`

SetCallId sets CallId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


