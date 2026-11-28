# AppInfo200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **int32** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**AppInfo200ResponseResults**](AppInfo200ResponseResults.md) |  | [optional] 

## Methods

### NewAppInfo200Response

`func NewAppInfo200Response() *AppInfo200Response`

NewAppInfo200Response instantiates a new AppInfo200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppInfo200ResponseWithDefaults

`func NewAppInfo200ResponseWithDefaults() *AppInfo200Response`

NewAppInfo200ResponseWithDefaults instantiates a new AppInfo200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *AppInfo200Response) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AppInfo200Response) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AppInfo200Response) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AppInfo200Response) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCode

`func (o *AppInfo200Response) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *AppInfo200Response) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *AppInfo200Response) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *AppInfo200Response) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *AppInfo200Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *AppInfo200Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *AppInfo200Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *AppInfo200Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *AppInfo200Response) GetResults() AppInfo200ResponseResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *AppInfo200Response) GetResultsOk() (*AppInfo200ResponseResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *AppInfo200Response) SetResults(v AppInfo200ResponseResults)`

SetResults sets Results field to given value.

### HasResults

`func (o *AppInfo200Response) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


