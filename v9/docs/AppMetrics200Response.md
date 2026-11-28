# AppMetrics200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **int32** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**AppMetrics200ResponseResults**](AppMetrics200ResponseResults.md) |  | [optional] 

## Methods

### NewAppMetrics200Response

`func NewAppMetrics200Response() *AppMetrics200Response`

NewAppMetrics200Response instantiates a new AppMetrics200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppMetrics200ResponseWithDefaults

`func NewAppMetrics200ResponseWithDefaults() *AppMetrics200Response`

NewAppMetrics200ResponseWithDefaults instantiates a new AppMetrics200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *AppMetrics200Response) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AppMetrics200Response) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AppMetrics200Response) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AppMetrics200Response) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCode

`func (o *AppMetrics200Response) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *AppMetrics200Response) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *AppMetrics200Response) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *AppMetrics200Response) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *AppMetrics200Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *AppMetrics200Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *AppMetrics200Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *AppMetrics200Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *AppMetrics200Response) GetResults() AppMetrics200ResponseResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *AppMetrics200Response) GetResultsOk() (*AppMetrics200ResponseResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *AppMetrics200Response) SetResults(v AppMetrics200ResponseResults)`

SetResults sets Results field to given value.

### HasResults

`func (o *AppMetrics200Response) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


