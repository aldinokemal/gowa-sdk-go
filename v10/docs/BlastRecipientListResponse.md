# BlastRecipientListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** |  | 
**Message** | **string** |  | 
**Results** | [**BlastRecipientListResponseAllOfResults**](BlastRecipientListResponseAllOfResults.md) |  | 

## Methods

### NewBlastRecipientListResponse

`func NewBlastRecipientListResponse(code string, message string, results BlastRecipientListResponseAllOfResults, ) *BlastRecipientListResponse`

NewBlastRecipientListResponse instantiates a new BlastRecipientListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastRecipientListResponseWithDefaults

`func NewBlastRecipientListResponseWithDefaults() *BlastRecipientListResponse`

NewBlastRecipientListResponseWithDefaults instantiates a new BlastRecipientListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *BlastRecipientListResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *BlastRecipientListResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *BlastRecipientListResponse) SetCode(v string)`

SetCode sets Code field to given value.


### GetMessage

`func (o *BlastRecipientListResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *BlastRecipientListResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *BlastRecipientListResponse) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetResults

`func (o *BlastRecipientListResponse) GetResults() BlastRecipientListResponseAllOfResults`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *BlastRecipientListResponse) GetResultsOk() (*BlastRecipientListResponseAllOfResults, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *BlastRecipientListResponse) SetResults(v BlastRecipientListResponseAllOfResults)`

SetResults sets Results field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


