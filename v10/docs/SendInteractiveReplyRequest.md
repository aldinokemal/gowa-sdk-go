# SendInteractiveReplyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** |  | 
**ReplyMessageId** | **string** | ID of the received business message, up to 128 UTF-8 bytes | 
**Kind** | **string** | button and template_button (as reported in webhook interactive_reply.kind) are aliases of buttons and template | 
**SelectedId** | Pointer to **string** | Row or button ID, required for list, buttons and template. Up to 512 UTF-8 bytes. | [optional] 
**Title** | **string** | Visible text of the chosen option, up to 1024 UTF-8 bytes | 
**Description** | Pointer to **string** | List row description, up to 1024 UTF-8 bytes (list only) | [optional] 
**Index** | Pointer to **int64** | Template button position (template only) | [optional] 
**Name** | Pointer to **string** | Button name, required for native_flow. Up to 128 UTF-8 bytes. | [optional] 
**ParamsJson** | Pointer to **string** | Native-flow response parameters as a JSON object string (native_flow only), up to 8192 UTF-8 bytes. For quick_reply and single_select, provide params_json.id or selected_id. | [optional] 

## Methods

### NewSendInteractiveReplyRequest

`func NewSendInteractiveReplyRequest(phone string, replyMessageId string, kind string, title string, ) *SendInteractiveReplyRequest`

NewSendInteractiveReplyRequest instantiates a new SendInteractiveReplyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendInteractiveReplyRequestWithDefaults

`func NewSendInteractiveReplyRequestWithDefaults() *SendInteractiveReplyRequest`

NewSendInteractiveReplyRequestWithDefaults instantiates a new SendInteractiveReplyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *SendInteractiveReplyRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *SendInteractiveReplyRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *SendInteractiveReplyRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetReplyMessageId

`func (o *SendInteractiveReplyRequest) GetReplyMessageId() string`

GetReplyMessageId returns the ReplyMessageId field if non-nil, zero value otherwise.

### GetReplyMessageIdOk

`func (o *SendInteractiveReplyRequest) GetReplyMessageIdOk() (*string, bool)`

GetReplyMessageIdOk returns a tuple with the ReplyMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplyMessageId

`func (o *SendInteractiveReplyRequest) SetReplyMessageId(v string)`

SetReplyMessageId sets ReplyMessageId field to given value.


### GetKind

`func (o *SendInteractiveReplyRequest) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *SendInteractiveReplyRequest) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *SendInteractiveReplyRequest) SetKind(v string)`

SetKind sets Kind field to given value.


### GetSelectedId

`func (o *SendInteractiveReplyRequest) GetSelectedId() string`

GetSelectedId returns the SelectedId field if non-nil, zero value otherwise.

### GetSelectedIdOk

`func (o *SendInteractiveReplyRequest) GetSelectedIdOk() (*string, bool)`

GetSelectedIdOk returns a tuple with the SelectedId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedId

`func (o *SendInteractiveReplyRequest) SetSelectedId(v string)`

SetSelectedId sets SelectedId field to given value.

### HasSelectedId

`func (o *SendInteractiveReplyRequest) HasSelectedId() bool`

HasSelectedId returns a boolean if a field has been set.

### GetTitle

`func (o *SendInteractiveReplyRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SendInteractiveReplyRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SendInteractiveReplyRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetDescription

`func (o *SendInteractiveReplyRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SendInteractiveReplyRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SendInteractiveReplyRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SendInteractiveReplyRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIndex

`func (o *SendInteractiveReplyRequest) GetIndex() int64`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *SendInteractiveReplyRequest) GetIndexOk() (*int64, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *SendInteractiveReplyRequest) SetIndex(v int64)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *SendInteractiveReplyRequest) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetName

`func (o *SendInteractiveReplyRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SendInteractiveReplyRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SendInteractiveReplyRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SendInteractiveReplyRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetParamsJson

`func (o *SendInteractiveReplyRequest) GetParamsJson() string`

GetParamsJson returns the ParamsJson field if non-nil, zero value otherwise.

### GetParamsJsonOk

`func (o *SendInteractiveReplyRequest) GetParamsJsonOk() (*string, bool)`

GetParamsJsonOk returns a tuple with the ParamsJson field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParamsJson

`func (o *SendInteractiveReplyRequest) SetParamsJson(v string)`

SetParamsJson sets ParamsJson field to given value.

### HasParamsJson

`func (o *SendInteractiveReplyRequest) HasParamsJson() bool`

HasParamsJson returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


