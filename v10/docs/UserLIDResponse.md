# UserLIDResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**UserLIDResponseResults**](UserLIDResponseResults.md) |  | [optional] 

## Methods

### NewUserLIDResponse

`func NewUserLIDResponse() *UserLIDResponse`

NewUserLIDResponse instantiates a new UserLIDResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserLIDResponseWithDefaults

`func NewUserLIDResponseWithDefaults() *UserLIDResponse`

NewUserLIDResponseWithDefaults instantiates a new UserLIDResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *UserLIDResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *UserLIDResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *UserLIDResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *UserLIDResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *UserLIDResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *UserLIDResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *UserLIDResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *UserLIDResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *UserLIDResponse) GetResults() UserLIDResponseResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *UserLIDResponse) GetResultsOk() (*UserLIDResponseResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *UserLIDResponse) SetResults(v UserLIDResponseResults)`

SetResults sets Results field to given value.

### HasResults

`func (o *UserLIDResponse) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


