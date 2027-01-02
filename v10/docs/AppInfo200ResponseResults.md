# AppInfo200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **string** |  | [optional] 
**Os** | Pointer to **string** |  | [optional] 
**BasePath** | Pointer to **string** |  | [optional] 
**StaticsRequireAuth** | Pointer to **bool** | When true, /statics requires authentication. While any device has a key, use the signed URL from REST and send the same Authorization header. Older servers omit this field. | [optional] [default to false]
**MaxFileSize** | Pointer to **int64** | Max document upload size in bytes | [optional] 
**MaxVideoSize** | Pointer to **int64** | Max video upload size in bytes | [optional] 
**MaxImageSize** | Pointer to **int64** | Max image upload size in bytes | [optional] 
**ChatwootEnabled** | Pointer to **bool** | Whether Chatwoot integration routes are registered | [optional] 
**RemoveAvatar** | Pointer to **bool** | Supports removing the selected account&#39;s profile photo. | [optional] 
**NewsletterManagement** | Pointer to **bool** | Supports creating channels and muting or unmuting their notifications. | [optional] 
**ProfileAbout** | Pointer to **bool** | Supports editing profile About text. | [optional] 
**GroupMembershipSettings** | Pointer to **bool** | Supports member add mode and join approval changes. | [optional] 
**PollVote** | Pointer to **bool** | Supports voting on stored polls. | [optional] 
**ChatMute** | Pointer to **bool** | Supports muting and unmuting chats. | [optional] 
**DeleteChat** | Pointer to **bool** | Supports deleting a chat and its local history. | [optional] 
**PrivacyUpdate** | Pointer to **bool** | Supports changing privacy settings with POST /user/my/privacy. | [optional] 
**VideoNote** | Pointer to **bool** | Supports &#x60;as_note&#x60; on POST /send/video. | [optional] 
**GroupStatus** | Pointer to **bool** | Supports &#x60;as_group_status&#x60; on POST /send/message, /send/image and /send/video. | [optional] 
**StatusStyling** | Pointer to **bool** | Supports colors and fonts for text statuses. | [optional] 
**CustomLinkPreview** | Pointer to **bool** | Supports custom titles, descriptions and thumbnail URLs. | [optional] 
**BlastSends** | Pointer to **bool** | Whether the REST Blast endpoints are available. Use this to enable Blast in the dashboard. | [optional] 
**ScheduledSends** | Pointer to **bool** | Whether send endpoints accept schedule fields and the /send/schedules routes exist | [optional] 
**DeviceProxy** | Pointer to **bool** | Whether devices accept their own proxy (proxy_url on POST /devices and the /devices/{device_id}/proxy routes). Absent before v10. | [optional] 
**DeviceApiKeys** | Pointer to **bool** | Whether administrators can issue Device API keys. True only with complete APP_BASIC_AUTH credentials and APP_STATICS_REQUIRE_AUTH&#x3D;true. Older servers omit this field. | [optional] 
**LoginCodeBody** | Pointer to **bool** | Whether the pairing phone number can be sent in the request body. | [optional] 
**WsEvents** | Pointer to **bool** | Whether /ws accepts an events query parameter and sends the selected webhook events. Older servers omit this field. | [optional] 
**ChatwootDeviceAutoCreate** | Pointer to **bool** | Whether PUT /devices/{device_id}/chatwoot/config can use auto_create and inbox_name in place of inbox_id. True only when Chatwoot is enabled and CHATWOOT_WEBHOOK_URL gives an absolute HTTP(S) webhook URL. Unrelated to the CHATWOOT_AUTO_CREATE setting. | [optional] 
**Labels** | Pointer to **bool** | Whether the /labels routes, POST /chat/{chat_jid}/label, the label_id chat filter and chat labels are available. Older servers omit this field. | [optional] 
**Voip** | Pointer to [**AppInfo200ResponseResultsVoip**](AppInfo200ResponseResultsVoip.md) |  | [optional] 
**VoiceCalls** | Pointer to **bool** | Direct voice controls and browser audio are available on this server. Each device must also meet the proxy and login requirements. | [optional] [default to false]
**VideoCalls** | Pointer to **bool** | The server and verified worker support experimental 1:1 browser video. A missing or false flag means video is unavailable. | [optional] [default to false]
**CallMedia** | Pointer to **bool** | Playback and recording are available for opted-in calls. | [optional] [default to false]
**WebhookHeaders** | Pointer to **bool** | Whether device webhooks accept webhook_headers and several comma-separated URLs. Absent before v10. | [optional] 

## Methods

### NewAppInfo200ResponseResults

`func NewAppInfo200ResponseResults() *AppInfo200ResponseResults`

NewAppInfo200ResponseResults instantiates a new AppInfo200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppInfo200ResponseResultsWithDefaults

`func NewAppInfo200ResponseResultsWithDefaults() *AppInfo200ResponseResults`

NewAppInfo200ResponseResultsWithDefaults instantiates a new AppInfo200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *AppInfo200ResponseResults) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *AppInfo200ResponseResults) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *AppInfo200ResponseResults) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *AppInfo200ResponseResults) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetOs

`func (o *AppInfo200ResponseResults) GetOs() string`

GetOs returns the Os field if non-nil, zero value otherwise.

### GetOsOk

`func (o *AppInfo200ResponseResults) GetOsOk() (*string, bool)`

GetOsOk returns a tuple with the Os field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOs

`func (o *AppInfo200ResponseResults) SetOs(v string)`

SetOs sets Os field to given value.

### HasOs

`func (o *AppInfo200ResponseResults) HasOs() bool`

HasOs returns a boolean if a field has been set.

### GetBasePath

`func (o *AppInfo200ResponseResults) GetBasePath() string`

GetBasePath returns the BasePath field if non-nil, zero value otherwise.

### GetBasePathOk

`func (o *AppInfo200ResponseResults) GetBasePathOk() (*string, bool)`

GetBasePathOk returns a tuple with the BasePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasePath

`func (o *AppInfo200ResponseResults) SetBasePath(v string)`

SetBasePath sets BasePath field to given value.

### HasBasePath

`func (o *AppInfo200ResponseResults) HasBasePath() bool`

HasBasePath returns a boolean if a field has been set.

### GetStaticsRequireAuth

`func (o *AppInfo200ResponseResults) GetStaticsRequireAuth() bool`

GetStaticsRequireAuth returns the StaticsRequireAuth field if non-nil, zero value otherwise.

### GetStaticsRequireAuthOk

`func (o *AppInfo200ResponseResults) GetStaticsRequireAuthOk() (*bool, bool)`

GetStaticsRequireAuthOk returns a tuple with the StaticsRequireAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaticsRequireAuth

`func (o *AppInfo200ResponseResults) SetStaticsRequireAuth(v bool)`

SetStaticsRequireAuth sets StaticsRequireAuth field to given value.

### HasStaticsRequireAuth

`func (o *AppInfo200ResponseResults) HasStaticsRequireAuth() bool`

HasStaticsRequireAuth returns a boolean if a field has been set.

### GetMaxFileSize

`func (o *AppInfo200ResponseResults) GetMaxFileSize() int64`

GetMaxFileSize returns the MaxFileSize field if non-nil, zero value otherwise.

### GetMaxFileSizeOk

`func (o *AppInfo200ResponseResults) GetMaxFileSizeOk() (*int64, bool)`

GetMaxFileSizeOk returns a tuple with the MaxFileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxFileSize

`func (o *AppInfo200ResponseResults) SetMaxFileSize(v int64)`

SetMaxFileSize sets MaxFileSize field to given value.

### HasMaxFileSize

`func (o *AppInfo200ResponseResults) HasMaxFileSize() bool`

HasMaxFileSize returns a boolean if a field has been set.

### GetMaxVideoSize

`func (o *AppInfo200ResponseResults) GetMaxVideoSize() int64`

GetMaxVideoSize returns the MaxVideoSize field if non-nil, zero value otherwise.

### GetMaxVideoSizeOk

`func (o *AppInfo200ResponseResults) GetMaxVideoSizeOk() (*int64, bool)`

GetMaxVideoSizeOk returns a tuple with the MaxVideoSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxVideoSize

`func (o *AppInfo200ResponseResults) SetMaxVideoSize(v int64)`

SetMaxVideoSize sets MaxVideoSize field to given value.

### HasMaxVideoSize

`func (o *AppInfo200ResponseResults) HasMaxVideoSize() bool`

HasMaxVideoSize returns a boolean if a field has been set.

### GetMaxImageSize

`func (o *AppInfo200ResponseResults) GetMaxImageSize() int64`

GetMaxImageSize returns the MaxImageSize field if non-nil, zero value otherwise.

### GetMaxImageSizeOk

`func (o *AppInfo200ResponseResults) GetMaxImageSizeOk() (*int64, bool)`

GetMaxImageSizeOk returns a tuple with the MaxImageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxImageSize

`func (o *AppInfo200ResponseResults) SetMaxImageSize(v int64)`

SetMaxImageSize sets MaxImageSize field to given value.

### HasMaxImageSize

`func (o *AppInfo200ResponseResults) HasMaxImageSize() bool`

HasMaxImageSize returns a boolean if a field has been set.

### GetChatwootEnabled

`func (o *AppInfo200ResponseResults) GetChatwootEnabled() bool`

GetChatwootEnabled returns the ChatwootEnabled field if non-nil, zero value otherwise.

### GetChatwootEnabledOk

`func (o *AppInfo200ResponseResults) GetChatwootEnabledOk() (*bool, bool)`

GetChatwootEnabledOk returns a tuple with the ChatwootEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatwootEnabled

`func (o *AppInfo200ResponseResults) SetChatwootEnabled(v bool)`

SetChatwootEnabled sets ChatwootEnabled field to given value.

### HasChatwootEnabled

`func (o *AppInfo200ResponseResults) HasChatwootEnabled() bool`

HasChatwootEnabled returns a boolean if a field has been set.

### GetRemoveAvatar

`func (o *AppInfo200ResponseResults) GetRemoveAvatar() bool`

GetRemoveAvatar returns the RemoveAvatar field if non-nil, zero value otherwise.

### GetRemoveAvatarOk

`func (o *AppInfo200ResponseResults) GetRemoveAvatarOk() (*bool, bool)`

GetRemoveAvatarOk returns a tuple with the RemoveAvatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveAvatar

`func (o *AppInfo200ResponseResults) SetRemoveAvatar(v bool)`

SetRemoveAvatar sets RemoveAvatar field to given value.

### HasRemoveAvatar

`func (o *AppInfo200ResponseResults) HasRemoveAvatar() bool`

HasRemoveAvatar returns a boolean if a field has been set.

### GetNewsletterManagement

`func (o *AppInfo200ResponseResults) GetNewsletterManagement() bool`

GetNewsletterManagement returns the NewsletterManagement field if non-nil, zero value otherwise.

### GetNewsletterManagementOk

`func (o *AppInfo200ResponseResults) GetNewsletterManagementOk() (*bool, bool)`

GetNewsletterManagementOk returns a tuple with the NewsletterManagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewsletterManagement

`func (o *AppInfo200ResponseResults) SetNewsletterManagement(v bool)`

SetNewsletterManagement sets NewsletterManagement field to given value.

### HasNewsletterManagement

`func (o *AppInfo200ResponseResults) HasNewsletterManagement() bool`

HasNewsletterManagement returns a boolean if a field has been set.

### GetProfileAbout

`func (o *AppInfo200ResponseResults) GetProfileAbout() bool`

GetProfileAbout returns the ProfileAbout field if non-nil, zero value otherwise.

### GetProfileAboutOk

`func (o *AppInfo200ResponseResults) GetProfileAboutOk() (*bool, bool)`

GetProfileAboutOk returns a tuple with the ProfileAbout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfileAbout

`func (o *AppInfo200ResponseResults) SetProfileAbout(v bool)`

SetProfileAbout sets ProfileAbout field to given value.

### HasProfileAbout

`func (o *AppInfo200ResponseResults) HasProfileAbout() bool`

HasProfileAbout returns a boolean if a field has been set.

### GetGroupMembershipSettings

`func (o *AppInfo200ResponseResults) GetGroupMembershipSettings() bool`

GetGroupMembershipSettings returns the GroupMembershipSettings field if non-nil, zero value otherwise.

### GetGroupMembershipSettingsOk

`func (o *AppInfo200ResponseResults) GetGroupMembershipSettingsOk() (*bool, bool)`

GetGroupMembershipSettingsOk returns a tuple with the GroupMembershipSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupMembershipSettings

`func (o *AppInfo200ResponseResults) SetGroupMembershipSettings(v bool)`

SetGroupMembershipSettings sets GroupMembershipSettings field to given value.

### HasGroupMembershipSettings

`func (o *AppInfo200ResponseResults) HasGroupMembershipSettings() bool`

HasGroupMembershipSettings returns a boolean if a field has been set.

### GetPollVote

`func (o *AppInfo200ResponseResults) GetPollVote() bool`

GetPollVote returns the PollVote field if non-nil, zero value otherwise.

### GetPollVoteOk

`func (o *AppInfo200ResponseResults) GetPollVoteOk() (*bool, bool)`

GetPollVoteOk returns a tuple with the PollVote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPollVote

`func (o *AppInfo200ResponseResults) SetPollVote(v bool)`

SetPollVote sets PollVote field to given value.

### HasPollVote

`func (o *AppInfo200ResponseResults) HasPollVote() bool`

HasPollVote returns a boolean if a field has been set.

### GetChatMute

`func (o *AppInfo200ResponseResults) GetChatMute() bool`

GetChatMute returns the ChatMute field if non-nil, zero value otherwise.

### GetChatMuteOk

`func (o *AppInfo200ResponseResults) GetChatMuteOk() (*bool, bool)`

GetChatMuteOk returns a tuple with the ChatMute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatMute

`func (o *AppInfo200ResponseResults) SetChatMute(v bool)`

SetChatMute sets ChatMute field to given value.

### HasChatMute

`func (o *AppInfo200ResponseResults) HasChatMute() bool`

HasChatMute returns a boolean if a field has been set.

### GetDeleteChat

`func (o *AppInfo200ResponseResults) GetDeleteChat() bool`

GetDeleteChat returns the DeleteChat field if non-nil, zero value otherwise.

### GetDeleteChatOk

`func (o *AppInfo200ResponseResults) GetDeleteChatOk() (*bool, bool)`

GetDeleteChatOk returns a tuple with the DeleteChat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleteChat

`func (o *AppInfo200ResponseResults) SetDeleteChat(v bool)`

SetDeleteChat sets DeleteChat field to given value.

### HasDeleteChat

`func (o *AppInfo200ResponseResults) HasDeleteChat() bool`

HasDeleteChat returns a boolean if a field has been set.

### GetPrivacyUpdate

`func (o *AppInfo200ResponseResults) GetPrivacyUpdate() bool`

GetPrivacyUpdate returns the PrivacyUpdate field if non-nil, zero value otherwise.

### GetPrivacyUpdateOk

`func (o *AppInfo200ResponseResults) GetPrivacyUpdateOk() (*bool, bool)`

GetPrivacyUpdateOk returns a tuple with the PrivacyUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivacyUpdate

`func (o *AppInfo200ResponseResults) SetPrivacyUpdate(v bool)`

SetPrivacyUpdate sets PrivacyUpdate field to given value.

### HasPrivacyUpdate

`func (o *AppInfo200ResponseResults) HasPrivacyUpdate() bool`

HasPrivacyUpdate returns a boolean if a field has been set.

### GetVideoNote

`func (o *AppInfo200ResponseResults) GetVideoNote() bool`

GetVideoNote returns the VideoNote field if non-nil, zero value otherwise.

### GetVideoNoteOk

`func (o *AppInfo200ResponseResults) GetVideoNoteOk() (*bool, bool)`

GetVideoNoteOk returns a tuple with the VideoNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoNote

`func (o *AppInfo200ResponseResults) SetVideoNote(v bool)`

SetVideoNote sets VideoNote field to given value.

### HasVideoNote

`func (o *AppInfo200ResponseResults) HasVideoNote() bool`

HasVideoNote returns a boolean if a field has been set.

### GetGroupStatus

`func (o *AppInfo200ResponseResults) GetGroupStatus() bool`

GetGroupStatus returns the GroupStatus field if non-nil, zero value otherwise.

### GetGroupStatusOk

`func (o *AppInfo200ResponseResults) GetGroupStatusOk() (*bool, bool)`

GetGroupStatusOk returns a tuple with the GroupStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupStatus

`func (o *AppInfo200ResponseResults) SetGroupStatus(v bool)`

SetGroupStatus sets GroupStatus field to given value.

### HasGroupStatus

`func (o *AppInfo200ResponseResults) HasGroupStatus() bool`

HasGroupStatus returns a boolean if a field has been set.

### GetStatusStyling

`func (o *AppInfo200ResponseResults) GetStatusStyling() bool`

GetStatusStyling returns the StatusStyling field if non-nil, zero value otherwise.

### GetStatusStylingOk

`func (o *AppInfo200ResponseResults) GetStatusStylingOk() (*bool, bool)`

GetStatusStylingOk returns a tuple with the StatusStyling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusStyling

`func (o *AppInfo200ResponseResults) SetStatusStyling(v bool)`

SetStatusStyling sets StatusStyling field to given value.

### HasStatusStyling

`func (o *AppInfo200ResponseResults) HasStatusStyling() bool`

HasStatusStyling returns a boolean if a field has been set.

### GetCustomLinkPreview

`func (o *AppInfo200ResponseResults) GetCustomLinkPreview() bool`

GetCustomLinkPreview returns the CustomLinkPreview field if non-nil, zero value otherwise.

### GetCustomLinkPreviewOk

`func (o *AppInfo200ResponseResults) GetCustomLinkPreviewOk() (*bool, bool)`

GetCustomLinkPreviewOk returns a tuple with the CustomLinkPreview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomLinkPreview

`func (o *AppInfo200ResponseResults) SetCustomLinkPreview(v bool)`

SetCustomLinkPreview sets CustomLinkPreview field to given value.

### HasCustomLinkPreview

`func (o *AppInfo200ResponseResults) HasCustomLinkPreview() bool`

HasCustomLinkPreview returns a boolean if a field has been set.

### GetBlastSends

`func (o *AppInfo200ResponseResults) GetBlastSends() bool`

GetBlastSends returns the BlastSends field if non-nil, zero value otherwise.

### GetBlastSendsOk

`func (o *AppInfo200ResponseResults) GetBlastSendsOk() (*bool, bool)`

GetBlastSendsOk returns a tuple with the BlastSends field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlastSends

`func (o *AppInfo200ResponseResults) SetBlastSends(v bool)`

SetBlastSends sets BlastSends field to given value.

### HasBlastSends

`func (o *AppInfo200ResponseResults) HasBlastSends() bool`

HasBlastSends returns a boolean if a field has been set.

### GetScheduledSends

`func (o *AppInfo200ResponseResults) GetScheduledSends() bool`

GetScheduledSends returns the ScheduledSends field if non-nil, zero value otherwise.

### GetScheduledSendsOk

`func (o *AppInfo200ResponseResults) GetScheduledSendsOk() (*bool, bool)`

GetScheduledSendsOk returns a tuple with the ScheduledSends field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledSends

`func (o *AppInfo200ResponseResults) SetScheduledSends(v bool)`

SetScheduledSends sets ScheduledSends field to given value.

### HasScheduledSends

`func (o *AppInfo200ResponseResults) HasScheduledSends() bool`

HasScheduledSends returns a boolean if a field has been set.

### GetDeviceProxy

`func (o *AppInfo200ResponseResults) GetDeviceProxy() bool`

GetDeviceProxy returns the DeviceProxy field if non-nil, zero value otherwise.

### GetDeviceProxyOk

`func (o *AppInfo200ResponseResults) GetDeviceProxyOk() (*bool, bool)`

GetDeviceProxyOk returns a tuple with the DeviceProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceProxy

`func (o *AppInfo200ResponseResults) SetDeviceProxy(v bool)`

SetDeviceProxy sets DeviceProxy field to given value.

### HasDeviceProxy

`func (o *AppInfo200ResponseResults) HasDeviceProxy() bool`

HasDeviceProxy returns a boolean if a field has been set.

### GetDeviceApiKeys

`func (o *AppInfo200ResponseResults) GetDeviceApiKeys() bool`

GetDeviceApiKeys returns the DeviceApiKeys field if non-nil, zero value otherwise.

### GetDeviceApiKeysOk

`func (o *AppInfo200ResponseResults) GetDeviceApiKeysOk() (*bool, bool)`

GetDeviceApiKeysOk returns a tuple with the DeviceApiKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceApiKeys

`func (o *AppInfo200ResponseResults) SetDeviceApiKeys(v bool)`

SetDeviceApiKeys sets DeviceApiKeys field to given value.

### HasDeviceApiKeys

`func (o *AppInfo200ResponseResults) HasDeviceApiKeys() bool`

HasDeviceApiKeys returns a boolean if a field has been set.

### GetLoginCodeBody

`func (o *AppInfo200ResponseResults) GetLoginCodeBody() bool`

GetLoginCodeBody returns the LoginCodeBody field if non-nil, zero value otherwise.

### GetLoginCodeBodyOk

`func (o *AppInfo200ResponseResults) GetLoginCodeBodyOk() (*bool, bool)`

GetLoginCodeBodyOk returns a tuple with the LoginCodeBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoginCodeBody

`func (o *AppInfo200ResponseResults) SetLoginCodeBody(v bool)`

SetLoginCodeBody sets LoginCodeBody field to given value.

### HasLoginCodeBody

`func (o *AppInfo200ResponseResults) HasLoginCodeBody() bool`

HasLoginCodeBody returns a boolean if a field has been set.

### GetWsEvents

`func (o *AppInfo200ResponseResults) GetWsEvents() bool`

GetWsEvents returns the WsEvents field if non-nil, zero value otherwise.

### GetWsEventsOk

`func (o *AppInfo200ResponseResults) GetWsEventsOk() (*bool, bool)`

GetWsEventsOk returns a tuple with the WsEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWsEvents

`func (o *AppInfo200ResponseResults) SetWsEvents(v bool)`

SetWsEvents sets WsEvents field to given value.

### HasWsEvents

`func (o *AppInfo200ResponseResults) HasWsEvents() bool`

HasWsEvents returns a boolean if a field has been set.

### GetChatwootDeviceAutoCreate

`func (o *AppInfo200ResponseResults) GetChatwootDeviceAutoCreate() bool`

GetChatwootDeviceAutoCreate returns the ChatwootDeviceAutoCreate field if non-nil, zero value otherwise.

### GetChatwootDeviceAutoCreateOk

`func (o *AppInfo200ResponseResults) GetChatwootDeviceAutoCreateOk() (*bool, bool)`

GetChatwootDeviceAutoCreateOk returns a tuple with the ChatwootDeviceAutoCreate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChatwootDeviceAutoCreate

`func (o *AppInfo200ResponseResults) SetChatwootDeviceAutoCreate(v bool)`

SetChatwootDeviceAutoCreate sets ChatwootDeviceAutoCreate field to given value.

### HasChatwootDeviceAutoCreate

`func (o *AppInfo200ResponseResults) HasChatwootDeviceAutoCreate() bool`

HasChatwootDeviceAutoCreate returns a boolean if a field has been set.

### GetLabels

`func (o *AppInfo200ResponseResults) GetLabels() bool`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *AppInfo200ResponseResults) GetLabelsOk() (*bool, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *AppInfo200ResponseResults) SetLabels(v bool)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *AppInfo200ResponseResults) HasLabels() bool`

HasLabels returns a boolean if a field has been set.

### GetVoip

`func (o *AppInfo200ResponseResults) GetVoip() AppInfo200ResponseResultsVoip`

GetVoip returns the Voip field if non-nil, zero value otherwise.

### GetVoipOk

`func (o *AppInfo200ResponseResults) GetVoipOk() (*AppInfo200ResponseResultsVoip, bool)`

GetVoipOk returns a tuple with the Voip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoip

`func (o *AppInfo200ResponseResults) SetVoip(v AppInfo200ResponseResultsVoip)`

SetVoip sets Voip field to given value.

### HasVoip

`func (o *AppInfo200ResponseResults) HasVoip() bool`

HasVoip returns a boolean if a field has been set.

### GetVoiceCalls

`func (o *AppInfo200ResponseResults) GetVoiceCalls() bool`

GetVoiceCalls returns the VoiceCalls field if non-nil, zero value otherwise.

### GetVoiceCallsOk

`func (o *AppInfo200ResponseResults) GetVoiceCallsOk() (*bool, bool)`

GetVoiceCallsOk returns a tuple with the VoiceCalls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceCalls

`func (o *AppInfo200ResponseResults) SetVoiceCalls(v bool)`

SetVoiceCalls sets VoiceCalls field to given value.

### HasVoiceCalls

`func (o *AppInfo200ResponseResults) HasVoiceCalls() bool`

HasVoiceCalls returns a boolean if a field has been set.

### GetVideoCalls

`func (o *AppInfo200ResponseResults) GetVideoCalls() bool`

GetVideoCalls returns the VideoCalls field if non-nil, zero value otherwise.

### GetVideoCallsOk

`func (o *AppInfo200ResponseResults) GetVideoCallsOk() (*bool, bool)`

GetVideoCallsOk returns a tuple with the VideoCalls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoCalls

`func (o *AppInfo200ResponseResults) SetVideoCalls(v bool)`

SetVideoCalls sets VideoCalls field to given value.

### HasVideoCalls

`func (o *AppInfo200ResponseResults) HasVideoCalls() bool`

HasVideoCalls returns a boolean if a field has been set.

### GetCallMedia

`func (o *AppInfo200ResponseResults) GetCallMedia() bool`

GetCallMedia returns the CallMedia field if non-nil, zero value otherwise.

### GetCallMediaOk

`func (o *AppInfo200ResponseResults) GetCallMediaOk() (*bool, bool)`

GetCallMediaOk returns a tuple with the CallMedia field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallMedia

`func (o *AppInfo200ResponseResults) SetCallMedia(v bool)`

SetCallMedia sets CallMedia field to given value.

### HasCallMedia

`func (o *AppInfo200ResponseResults) HasCallMedia() bool`

HasCallMedia returns a boolean if a field has been set.

### GetWebhookHeaders

`func (o *AppInfo200ResponseResults) GetWebhookHeaders() bool`

GetWebhookHeaders returns the WebhookHeaders field if non-nil, zero value otherwise.

### GetWebhookHeadersOk

`func (o *AppInfo200ResponseResults) GetWebhookHeadersOk() (*bool, bool)`

GetWebhookHeadersOk returns a tuple with the WebhookHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookHeaders

`func (o *AppInfo200ResponseResults) SetWebhookHeaders(v bool)`

SetWebhookHeaders sets WebhookHeaders field to given value.

### HasWebhookHeaders

`func (o *AppInfo200ResponseResults) HasWebhookHeaders() bool`

HasWebhookHeaders returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


