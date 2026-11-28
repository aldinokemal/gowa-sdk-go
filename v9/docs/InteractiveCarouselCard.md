# InteractiveCarouselCard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Maximum 256 bytes. | [optional] 
**Body** | **string** | Required nonblank text, maximum 4096 bytes. | 
**Footer** | Pointer to **string** | Maximum 256 bytes. | [optional] 
**ImageBase64** | Pointer to **string** | Optional raw standard base64 JPEG or PNG, without a data URL prefix. Maximum 2800000 encoded characters and 2000000 decoded bytes, also subject to the configured image limit. Maximum 4096 pixels per side. Resized, JPEG-encoded, thumbnailed, and uploaded before sending.  | [optional] 
**Buttons** | [**[]InteractiveNativeFlowButton**](InteractiveNativeFlowButton.md) |  | 

## Methods

### NewInteractiveCarouselCard

`func NewInteractiveCarouselCard(body string, buttons []InteractiveNativeFlowButton, ) *InteractiveCarouselCard`

NewInteractiveCarouselCard instantiates a new InteractiveCarouselCard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInteractiveCarouselCardWithDefaults

`func NewInteractiveCarouselCardWithDefaults() *InteractiveCarouselCard`

NewInteractiveCarouselCardWithDefaults instantiates a new InteractiveCarouselCard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *InteractiveCarouselCard) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *InteractiveCarouselCard) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *InteractiveCarouselCard) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *InteractiveCarouselCard) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetBody

`func (o *InteractiveCarouselCard) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *InteractiveCarouselCard) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *InteractiveCarouselCard) SetBody(v string)`

SetBody sets Body field to given value.


### GetFooter

`func (o *InteractiveCarouselCard) GetFooter() string`

GetFooter returns the Footer field if non-nil, zero value otherwise.

### GetFooterOk

`func (o *InteractiveCarouselCard) GetFooterOk() (*string, bool)`

GetFooterOk returns a tuple with the Footer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooter

`func (o *InteractiveCarouselCard) SetFooter(v string)`

SetFooter sets Footer field to given value.

### HasFooter

`func (o *InteractiveCarouselCard) HasFooter() bool`

HasFooter returns a boolean if a field has been set.

### GetImageBase64

`func (o *InteractiveCarouselCard) GetImageBase64() string`

GetImageBase64 returns the ImageBase64 field if non-nil, zero value otherwise.

### GetImageBase64Ok

`func (o *InteractiveCarouselCard) GetImageBase64Ok() (*string, bool)`

GetImageBase64Ok returns a tuple with the ImageBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageBase64

`func (o *InteractiveCarouselCard) SetImageBase64(v string)`

SetImageBase64 sets ImageBase64 field to given value.

### HasImageBase64

`func (o *InteractiveCarouselCard) HasImageBase64() bool`

HasImageBase64 returns a boolean if a field has been set.

### GetButtons

`func (o *InteractiveCarouselCard) GetButtons() []InteractiveNativeFlowButton`

GetButtons returns the Buttons field if non-nil, zero value otherwise.

### GetButtonsOk

`func (o *InteractiveCarouselCard) GetButtonsOk() (*[]InteractiveNativeFlowButton, bool)`

GetButtonsOk returns a tuple with the Buttons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtons

`func (o *InteractiveCarouselCard) SetButtons(v []InteractiveNativeFlowButton)`

SetButtons sets Buttons field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


