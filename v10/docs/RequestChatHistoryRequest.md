# RequestChatHistoryRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int32** | Number of older messages to request from the phone. Omit it, or send 0, to use the default of 50. | [optional] [default to 50]

## Methods

### NewRequestChatHistoryRequest

`func NewRequestChatHistoryRequest() *RequestChatHistoryRequest`

NewRequestChatHistoryRequest instantiates a new RequestChatHistoryRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestChatHistoryRequestWithDefaults

`func NewRequestChatHistoryRequestWithDefaults() *RequestChatHistoryRequest`

NewRequestChatHistoryRequestWithDefaults instantiates a new RequestChatHistoryRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *RequestChatHistoryRequest) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *RequestChatHistoryRequest) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *RequestChatHistoryRequest) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *RequestChatHistoryRequest) HasCount() bool`

HasCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


