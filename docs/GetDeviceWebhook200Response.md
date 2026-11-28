# GetDeviceWebhook200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **int32** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Results** | Pointer to [**GetDeviceWebhook200ResponseResults**](GetDeviceWebhook200ResponseResults.md) |  | [optional] 

## Methods

### NewGetDeviceWebhook200Response

`func NewGetDeviceWebhook200Response() *GetDeviceWebhook200Response`

NewGetDeviceWebhook200Response instantiates a new GetDeviceWebhook200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDeviceWebhook200ResponseWithDefaults

`func NewGetDeviceWebhook200ResponseWithDefaults() *GetDeviceWebhook200Response`

NewGetDeviceWebhook200ResponseWithDefaults instantiates a new GetDeviceWebhook200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetDeviceWebhook200Response) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetDeviceWebhook200Response) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetDeviceWebhook200Response) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GetDeviceWebhook200Response) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCode

`func (o *GetDeviceWebhook200Response) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetDeviceWebhook200Response) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetDeviceWebhook200Response) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetDeviceWebhook200Response) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *GetDeviceWebhook200Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetDeviceWebhook200Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetDeviceWebhook200Response) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *GetDeviceWebhook200Response) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetResults

`func (o *GetDeviceWebhook200Response) GetResults() GetDeviceWebhook200ResponseResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *GetDeviceWebhook200Response) GetResultsOk() (*GetDeviceWebhook200ResponseResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *GetDeviceWebhook200Response) SetResults(v GetDeviceWebhook200ResponseResults)`

SetResults sets Results field to given value.

### HasResults

`func (o *GetDeviceWebhook200Response) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


