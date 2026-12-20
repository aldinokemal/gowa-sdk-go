# ErrorSendLimitedResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RetryAfter** | Pointer to **int32** | Seconds until the send is admitted. | [optional] 

## Methods

### NewErrorSendLimitedResults

`func NewErrorSendLimitedResults() *ErrorSendLimitedResults`

NewErrorSendLimitedResults instantiates a new ErrorSendLimitedResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewErrorSendLimitedResultsWithDefaults

`func NewErrorSendLimitedResultsWithDefaults() *ErrorSendLimitedResults`

NewErrorSendLimitedResultsWithDefaults instantiates a new ErrorSendLimitedResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRetryAfter

`func (o *ErrorSendLimitedResults) GetRetryAfter() int32`

GetRetryAfter returns the RetryAfter field if non-nil, zero value otherwise.

### GetRetryAfterOk

`func (o *ErrorSendLimitedResults) GetRetryAfterOk() (*int32, bool)`

GetRetryAfterOk returns a tuple with the RetryAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryAfter

`func (o *ErrorSendLimitedResults) SetRetryAfter(v int32)`

SetRetryAfter sets RetryAfter field to given value.

### HasRetryAfter

`func (o *ErrorSendLimitedResults) HasRetryAfter() bool`

HasRetryAfter returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


