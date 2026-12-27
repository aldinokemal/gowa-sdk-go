# NewsletterMediaDownloadResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerId** | Pointer to **int64** |  | [optional] 
**MessageId** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**MediaType** | Pointer to **string** |  | [optional] 
**MimeType** | Pointer to **string** |  | [optional] 
**Filename** | Pointer to **string** |  | [optional] 
**FilePath** | Pointer to **string** | Relative GOWA path under statics/media for local or S3 storage. Use file_url to fetch the file. | [optional] 
**FileUrl** | Pointer to **string** | Saved file URL under /statics. While any key is active, use the full signed URL with the same Authorization header. A Device API key needs whatsapp:read. Otherwise send Basic Auth when statics_require_auth is true. | [optional] 
**FileSize** | Pointer to **int64** |  | [optional] 

## Methods

### NewNewsletterMediaDownloadResponseResults

`func NewNewsletterMediaDownloadResponseResults() *NewsletterMediaDownloadResponseResults`

NewNewsletterMediaDownloadResponseResults instantiates a new NewsletterMediaDownloadResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterMediaDownloadResponseResultsWithDefaults

`func NewNewsletterMediaDownloadResponseResultsWithDefaults() *NewsletterMediaDownloadResponseResults`

NewNewsletterMediaDownloadResponseResultsWithDefaults instantiates a new NewsletterMediaDownloadResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerId

`func (o *NewsletterMediaDownloadResponseResults) GetServerId() int64`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *NewsletterMediaDownloadResponseResults) GetServerIdOk() (*int64, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *NewsletterMediaDownloadResponseResults) SetServerId(v int64)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *NewsletterMediaDownloadResponseResults) HasServerId() bool`

HasServerId returns a boolean if a field has been set.

### GetMessageId

`func (o *NewsletterMediaDownloadResponseResults) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *NewsletterMediaDownloadResponseResults) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *NewsletterMediaDownloadResponseResults) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *NewsletterMediaDownloadResponseResults) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetStatus

`func (o *NewsletterMediaDownloadResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *NewsletterMediaDownloadResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *NewsletterMediaDownloadResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *NewsletterMediaDownloadResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMediaType

`func (o *NewsletterMediaDownloadResponseResults) GetMediaType() string`

GetMediaType returns the MediaType field if non-nil, zero value otherwise.

### GetMediaTypeOk

`func (o *NewsletterMediaDownloadResponseResults) GetMediaTypeOk() (*string, bool)`

GetMediaTypeOk returns a tuple with the MediaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaType

`func (o *NewsletterMediaDownloadResponseResults) SetMediaType(v string)`

SetMediaType sets MediaType field to given value.

### HasMediaType

`func (o *NewsletterMediaDownloadResponseResults) HasMediaType() bool`

HasMediaType returns a boolean if a field has been set.

### GetMimeType

`func (o *NewsletterMediaDownloadResponseResults) GetMimeType() string`

GetMimeType returns the MimeType field if non-nil, zero value otherwise.

### GetMimeTypeOk

`func (o *NewsletterMediaDownloadResponseResults) GetMimeTypeOk() (*string, bool)`

GetMimeTypeOk returns a tuple with the MimeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMimeType

`func (o *NewsletterMediaDownloadResponseResults) SetMimeType(v string)`

SetMimeType sets MimeType field to given value.

### HasMimeType

`func (o *NewsletterMediaDownloadResponseResults) HasMimeType() bool`

HasMimeType returns a boolean if a field has been set.

### GetFilename

`func (o *NewsletterMediaDownloadResponseResults) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *NewsletterMediaDownloadResponseResults) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *NewsletterMediaDownloadResponseResults) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *NewsletterMediaDownloadResponseResults) HasFilename() bool`

HasFilename returns a boolean if a field has been set.

### GetFilePath

`func (o *NewsletterMediaDownloadResponseResults) GetFilePath() string`

GetFilePath returns the FilePath field if non-nil, zero value otherwise.

### GetFilePathOk

`func (o *NewsletterMediaDownloadResponseResults) GetFilePathOk() (*string, bool)`

GetFilePathOk returns a tuple with the FilePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilePath

`func (o *NewsletterMediaDownloadResponseResults) SetFilePath(v string)`

SetFilePath sets FilePath field to given value.

### HasFilePath

`func (o *NewsletterMediaDownloadResponseResults) HasFilePath() bool`

HasFilePath returns a boolean if a field has been set.

### GetFileUrl

`func (o *NewsletterMediaDownloadResponseResults) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *NewsletterMediaDownloadResponseResults) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *NewsletterMediaDownloadResponseResults) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.

### HasFileUrl

`func (o *NewsletterMediaDownloadResponseResults) HasFileUrl() bool`

HasFileUrl returns a boolean if a field has been set.

### GetFileSize

`func (o *NewsletterMediaDownloadResponseResults) GetFileSize() int64`

GetFileSize returns the FileSize field if non-nil, zero value otherwise.

### GetFileSizeOk

`func (o *NewsletterMediaDownloadResponseResults) GetFileSizeOk() (*int64, bool)`

GetFileSizeOk returns a tuple with the FileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSize

`func (o *NewsletterMediaDownloadResponseResults) SetFileSize(v int64)`

SetFileSize sets FileSize field to given value.

### HasFileSize

`func (o *NewsletterMediaDownloadResponseResults) HasFileSize() bool`

HasFileSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


