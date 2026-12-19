# CreateLabelRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Color** | Pointer to **int32** | Index into WhatsApp&#39;s 20-color label palette. If omitted, creation uses 0 and an update keeps the existing color. | [optional] 

## Methods

### NewCreateLabelRequest

`func NewCreateLabelRequest(name string, ) *CreateLabelRequest`

NewCreateLabelRequest instantiates a new CreateLabelRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateLabelRequestWithDefaults

`func NewCreateLabelRequestWithDefaults() *CreateLabelRequest`

NewCreateLabelRequestWithDefaults instantiates a new CreateLabelRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CreateLabelRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateLabelRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateLabelRequest) SetName(v string)`

SetName sets Name field to given value.


### GetColor

`func (o *CreateLabelRequest) GetColor() int32`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *CreateLabelRequest) GetColorOk() (*int32, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *CreateLabelRequest) SetColor(v int32)`

SetColor sets Color field to given value.

### HasColor

`func (o *CreateLabelRequest) HasColor() bool`

HasColor returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


