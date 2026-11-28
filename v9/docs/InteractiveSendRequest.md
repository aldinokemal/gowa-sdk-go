# InteractiveSendRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** | Phone number or full individual user or group JID. | 
**Body** | **string** | Required nonblank text, maximum 4096 bytes. | 
**Footer** | Pointer to **string** | Maximum 256 bytes. | [optional] 
**Buttons** | Pointer to [**[]InteractiveNativeFlowButton**](InteractiveNativeFlowButton.md) |  | [optional] 
**Cards** | Pointer to [**[]InteractiveCarouselCard**](InteractiveCarouselCard.md) |  | [optional] 

## Methods

### NewInteractiveSendRequest

`func NewInteractiveSendRequest(phone string, body string, ) *InteractiveSendRequest`

NewInteractiveSendRequest instantiates a new InteractiveSendRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInteractiveSendRequestWithDefaults

`func NewInteractiveSendRequestWithDefaults() *InteractiveSendRequest`

NewInteractiveSendRequestWithDefaults instantiates a new InteractiveSendRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *InteractiveSendRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *InteractiveSendRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *InteractiveSendRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetBody

`func (o *InteractiveSendRequest) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *InteractiveSendRequest) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *InteractiveSendRequest) SetBody(v string)`

SetBody sets Body field to given value.


### GetFooter

`func (o *InteractiveSendRequest) GetFooter() string`

GetFooter returns the Footer field if non-nil, zero value otherwise.

### GetFooterOk

`func (o *InteractiveSendRequest) GetFooterOk() (*string, bool)`

GetFooterOk returns a tuple with the Footer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooter

`func (o *InteractiveSendRequest) SetFooter(v string)`

SetFooter sets Footer field to given value.

### HasFooter

`func (o *InteractiveSendRequest) HasFooter() bool`

HasFooter returns a boolean if a field has been set.

### GetButtons

`func (o *InteractiveSendRequest) GetButtons() []InteractiveNativeFlowButton`

GetButtons returns the Buttons field if non-nil, zero value otherwise.

### GetButtonsOk

`func (o *InteractiveSendRequest) GetButtonsOk() (*[]InteractiveNativeFlowButton, bool)`

GetButtonsOk returns a tuple with the Buttons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetButtons

`func (o *InteractiveSendRequest) SetButtons(v []InteractiveNativeFlowButton)`

SetButtons sets Buttons field to given value.

### HasButtons

`func (o *InteractiveSendRequest) HasButtons() bool`

HasButtons returns a boolean if a field has been set.

### GetCards

`func (o *InteractiveSendRequest) GetCards() []InteractiveCarouselCard`

GetCards returns the Cards field if non-nil, zero value otherwise.

### GetCardsOk

`func (o *InteractiveSendRequest) GetCardsOk() (*[]InteractiveCarouselCard, bool)`

GetCardsOk returns a tuple with the Cards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCards

`func (o *InteractiveSendRequest) SetCards(v []InteractiveCarouselCard)`

SetCards sets Cards field to given value.

### HasCards

`func (o *InteractiveSendRequest) HasCards() bool`

HasCards returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


