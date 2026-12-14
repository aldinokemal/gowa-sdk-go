# BlastPreview

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SenderRef** | Pointer to **string** | Opaque reference to the sending account in this slot. Only a full preview on a paired slot returns it. It grants no access. | [optional] 
**Total** | **int32** |  | 
**Valid** | **int32** |  | 
**Invalid** | **int32** |  | 
**EstimatedDurationSeconds** | **int32** | Minimum estimate from intervals alone, calculated as &#x60;max(0, valid - 1) * interval_seconds&#x60;.  | 
**Variables** | **[]string** | CSV headers available as template variables, including phone. | 
**Previews** | [**[]BlastPreviewPreviewsInner**](BlastPreviewPreviewsInner.md) | Rendered messages for the first valid rows. Empty for a CSV-only preview. | 
**Errors** | [**[]BlastPreviewErrorsInner**](BlastPreviewErrorsInner.md) | First 20 row errors. All invalid rows count toward &#x60;invalid&#x60;. | 

## Methods

### NewBlastPreview

`func NewBlastPreview(total int32, valid int32, invalid int32, estimatedDurationSeconds int32, variables []string, previews []BlastPreviewPreviewsInner, errors []BlastPreviewErrorsInner, ) *BlastPreview`

NewBlastPreview instantiates a new BlastPreview object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlastPreviewWithDefaults

`func NewBlastPreviewWithDefaults() *BlastPreview`

NewBlastPreviewWithDefaults instantiates a new BlastPreview object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSenderRef

`func (o *BlastPreview) GetSenderRef() string`

GetSenderRef returns the SenderRef field if non-nil, zero value otherwise.

### GetSenderRefOk

`func (o *BlastPreview) GetSenderRefOk() (*string, bool)`

GetSenderRefOk returns a tuple with the SenderRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderRef

`func (o *BlastPreview) SetSenderRef(v string)`

SetSenderRef sets SenderRef field to given value.

### HasSenderRef

`func (o *BlastPreview) HasSenderRef() bool`

HasSenderRef returns a boolean if a field has been set.

### GetTotal

`func (o *BlastPreview) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *BlastPreview) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *BlastPreview) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetValid

`func (o *BlastPreview) GetValid() int32`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *BlastPreview) GetValidOk() (*int32, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *BlastPreview) SetValid(v int32)`

SetValid sets Valid field to given value.


### GetInvalid

`func (o *BlastPreview) GetInvalid() int32`

GetInvalid returns the Invalid field if non-nil, zero value otherwise.

### GetInvalidOk

`func (o *BlastPreview) GetInvalidOk() (*int32, bool)`

GetInvalidOk returns a tuple with the Invalid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvalid

`func (o *BlastPreview) SetInvalid(v int32)`

SetInvalid sets Invalid field to given value.


### GetEstimatedDurationSeconds

`func (o *BlastPreview) GetEstimatedDurationSeconds() int32`

GetEstimatedDurationSeconds returns the EstimatedDurationSeconds field if non-nil, zero value otherwise.

### GetEstimatedDurationSecondsOk

`func (o *BlastPreview) GetEstimatedDurationSecondsOk() (*int32, bool)`

GetEstimatedDurationSecondsOk returns a tuple with the EstimatedDurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedDurationSeconds

`func (o *BlastPreview) SetEstimatedDurationSeconds(v int32)`

SetEstimatedDurationSeconds sets EstimatedDurationSeconds field to given value.


### GetVariables

`func (o *BlastPreview) GetVariables() []string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *BlastPreview) GetVariablesOk() (*[]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *BlastPreview) SetVariables(v []string)`

SetVariables sets Variables field to given value.


### GetPreviews

`func (o *BlastPreview) GetPreviews() []BlastPreviewPreviewsInner`

GetPreviews returns the Previews field if non-nil, zero value otherwise.

### GetPreviewsOk

`func (o *BlastPreview) GetPreviewsOk() (*[]BlastPreviewPreviewsInner, bool)`

GetPreviewsOk returns a tuple with the Previews field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviews

`func (o *BlastPreview) SetPreviews(v []BlastPreviewPreviewsInner)`

SetPreviews sets Previews field to given value.


### GetErrors

`func (o *BlastPreview) GetErrors() []BlastPreviewErrorsInner`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *BlastPreview) GetErrorsOk() (*[]BlastPreviewErrorsInner, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *BlastPreview) SetErrors(v []BlastPreviewErrorsInner)`

SetErrors sets Errors field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


