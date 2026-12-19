# UpdateMessageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** | Phone number with country code | 
**Message** | **string** | New message to send | 
**Link** | Pointer to **string** | Optional URL. When set, the edit is sent with a rich link preview (title, description, thumbnail) like /send/link. Appended to the message if not already present. On a channel (@newsletter) the edit replaces the whole post, including any image. | [optional] 
**MediaType** | Pointer to **string** | Set when message_id is an image or document message; the edit replaces its caption. WhatsApp ignores a plain-text edit of a media message. Rejected when it differs from the stored message&#39;s type. Cannot be combined with link. Optional for channels (@newsletter), where an edit copies the original message from one of the channel&#39;s latest 100 messages and replaces only its text or caption. | [optional] 

## Methods

### NewUpdateMessageRequest

`func NewUpdateMessageRequest(phone string, message string, ) *UpdateMessageRequest`

NewUpdateMessageRequest instantiates a new UpdateMessageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateMessageRequestWithDefaults

`func NewUpdateMessageRequestWithDefaults() *UpdateMessageRequest`

NewUpdateMessageRequestWithDefaults instantiates a new UpdateMessageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *UpdateMessageRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *UpdateMessageRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *UpdateMessageRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetMessage

`func (o *UpdateMessageRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *UpdateMessageRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *UpdateMessageRequest) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetLink

`func (o *UpdateMessageRequest) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *UpdateMessageRequest) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *UpdateMessageRequest) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *UpdateMessageRequest) HasLink() bool`

HasLink returns a boolean if a field has been set.

### GetMediaType

`func (o *UpdateMessageRequest) GetMediaType() string`

GetMediaType returns the MediaType field if non-nil, zero value otherwise.

### GetMediaTypeOk

`func (o *UpdateMessageRequest) GetMediaTypeOk() (*string, bool)`

GetMediaTypeOk returns a tuple with the MediaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaType

`func (o *UpdateMessageRequest) SetMediaType(v string)`

SetMediaType sets MediaType field to given value.

### HasMediaType

`func (o *UpdateMessageRequest) HasMediaType() bool`

HasMediaType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


