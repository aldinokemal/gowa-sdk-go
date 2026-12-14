# BlastPreviewResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** |  | 
**Message** | **string** |  | 
**Results** | [**BlastPreview**](BlastPreview.md) |  | 

## Methods

### NewBlastPreviewResponse

`func NewBlastPreviewResponse(code string, message string, results BlastPreview, ) *BlastPreviewResponse`

NewBlastPreviewResponse instantiates a new BlastPreviewResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastPreviewResponseWithDefaults

`func NewBlastPreviewResponseWithDefaults() *BlastPreviewResponse`

NewBlastPreviewResponseWithDefaults instantiates a new BlastPreviewResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *BlastPreviewResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *BlastPreviewResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *BlastPreviewResponse) SetCode(v string)`

SetCode sets Code field to given value.


### GetMessage

`func (o *BlastPreviewResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *BlastPreviewResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *BlastPreviewResponse) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetResults

`func (o *BlastPreviewResponse) GetResults() BlastPreview`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *BlastPreviewResponse) GetResultsOk() (*BlastPreview, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *BlastPreviewResponse) SetResults(v BlastPreview)`

SetResults sets Results field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


