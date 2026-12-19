# UpdateLabelRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Color** | Pointer to **int32** | Index into WhatsApp&#39;s 20-color label palette. If omitted, creation uses 0 and an update keeps the existing color. | [optional] 

## Methods

### NewUpdateLabelRequest

`func NewUpdateLabelRequest() *UpdateLabelRequest`

NewUpdateLabelRequest instantiates a new UpdateLabelRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateLabelRequestWithDefaults

`func NewUpdateLabelRequestWithDefaults() *UpdateLabelRequest`

NewUpdateLabelRequestWithDefaults instantiates a new UpdateLabelRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UpdateLabelRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateLabelRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateLabelRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateLabelRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetColor

`func (o *UpdateLabelRequest) GetColor() int32`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *UpdateLabelRequest) GetColorOk() (*int32, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *UpdateLabelRequest) SetColor(v int32)`

SetColor sets Color field to given value.

### HasColor

`func (o *UpdateLabelRequest) HasColor() bool`

HasColor returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


