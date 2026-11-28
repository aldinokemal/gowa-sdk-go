# CallLogCallMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallId** | Pointer to **string** | Call identifier, also usable with POST /call/reject | [optional] 
**AutoRejected** | Pointer to **bool** | Whether the call was rejected by WHATSAPP_AUTO_REJECT_CALL | [optional] 
**RemotePlatform** | Pointer to **string** | Caller platform, when reported | [optional] 
**RemoteVersion** | Pointer to **string** | Caller app version, when reported | [optional] 
**GroupJid** | Pointer to **string** | Group JID for group calls | [optional] 

## Methods

### NewCallLogCallMetadata

`func NewCallLogCallMetadata() *CallLogCallMetadata`

NewCallLogCallMetadata instantiates a new CallLogCallMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallLogCallMetadataWithDefaults

`func NewCallLogCallMetadataWithDefaults() *CallLogCallMetadata`

NewCallLogCallMetadataWithDefaults instantiates a new CallLogCallMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallId

`func (o *CallLogCallMetadata) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *CallLogCallMetadata) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *CallLogCallMetadata) SetCallId(v string)`

SetCallId sets CallId field to given value.

### HasCallId

`func (o *CallLogCallMetadata) HasCallId() bool`

HasCallId returns a boolean if a field has been set.

### GetAutoRejected

`func (o *CallLogCallMetadata) GetAutoRejected() bool`

GetAutoRejected returns the AutoRejected field if non-nil, zero value otherwise.

### GetAutoRejectedOk

`func (o *CallLogCallMetadata) GetAutoRejectedOk() (*bool, bool)`

GetAutoRejectedOk returns a tuple with the AutoRejected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoRejected

`func (o *CallLogCallMetadata) SetAutoRejected(v bool)`

SetAutoRejected sets AutoRejected field to given value.

### HasAutoRejected

`func (o *CallLogCallMetadata) HasAutoRejected() bool`

HasAutoRejected returns a boolean if a field has been set.

### GetRemotePlatform

`func (o *CallLogCallMetadata) GetRemotePlatform() string`

GetRemotePlatform returns the RemotePlatform field if non-nil, zero value otherwise.

### GetRemotePlatformOk

`func (o *CallLogCallMetadata) GetRemotePlatformOk() (*string, bool)`

GetRemotePlatformOk returns a tuple with the RemotePlatform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemotePlatform

`func (o *CallLogCallMetadata) SetRemotePlatform(v string)`

SetRemotePlatform sets RemotePlatform field to given value.

### HasRemotePlatform

`func (o *CallLogCallMetadata) HasRemotePlatform() bool`

HasRemotePlatform returns a boolean if a field has been set.

### GetRemoteVersion

`func (o *CallLogCallMetadata) GetRemoteVersion() string`

GetRemoteVersion returns the RemoteVersion field if non-nil, zero value otherwise.

### GetRemoteVersionOk

`func (o *CallLogCallMetadata) GetRemoteVersionOk() (*string, bool)`

GetRemoteVersionOk returns a tuple with the RemoteVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoteVersion

`func (o *CallLogCallMetadata) SetRemoteVersion(v string)`

SetRemoteVersion sets RemoteVersion field to given value.

### HasRemoteVersion

`func (o *CallLogCallMetadata) HasRemoteVersion() bool`

HasRemoteVersion returns a boolean if a field has been set.

### GetGroupJid

`func (o *CallLogCallMetadata) GetGroupJid() string`

GetGroupJid returns the GroupJid field if non-nil, zero value otherwise.

### GetGroupJidOk

`func (o *CallLogCallMetadata) GetGroupJidOk() (*string, bool)`

GetGroupJidOk returns a tuple with the GroupJid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupJid

`func (o *CallLogCallMetadata) SetGroupJid(v string)`

SetGroupJid sets GroupJid field to given value.

### HasGroupJid

`func (o *CallLogCallMetadata) HasGroupJid() bool`

HasGroupJid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


