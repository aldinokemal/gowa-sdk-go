# InteractiveNativeFlowButton

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Params** | **map[string]interface{}** | Maximum 16384 JSON bytes. quick_reply requires display_text and id; cta_url requires display_text and an absolute HTTP(S) url; cta_copy requires display_text and copy_code; cta_call requires display_text and phone_number. single_select requires title and nonempty sections, each with nonempty rows whose id and title are nonempty strings. send_location accepts an object such as {} and must be the sole button in a non-carousel message. All named text parameters must be nonempty strings.  | 

## Methods

### NewInteractiveNativeFlowButton

`func NewInteractiveNativeFlowButton(name string, params map[string]interface{}, ) *InteractiveNativeFlowButton`

NewInteractiveNativeFlowButton instantiates a new InteractiveNativeFlowButton object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInteractiveNativeFlowButtonWithDefaults

`func NewInteractiveNativeFlowButtonWithDefaults() *InteractiveNativeFlowButton`

NewInteractiveNativeFlowButtonWithDefaults instantiates a new InteractiveNativeFlowButton object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *InteractiveNativeFlowButton) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *InteractiveNativeFlowButton) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *InteractiveNativeFlowButton) SetName(v string)`

SetName sets Name field to given value.


### GetParams

`func (o *InteractiveNativeFlowButton) GetParams() map[string]interface{}`

GetParams returns the Params field if non-nil, zero value otherwise.

### GetParamsOk

`func (o *InteractiveNativeFlowButton) GetParamsOk() (*map[string]interface{}, bool)`

GetParamsOk returns a tuple with the Params field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParams

`func (o *InteractiveNativeFlowButton) SetParams(v map[string]interface{})`

SetParams sets Params field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


