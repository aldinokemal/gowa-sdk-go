# DownloadMessageMedia200ResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**MessageId** | Pointer to **string** |  | [optional] 
**MediaType** | Pointer to **string** |  | [optional] 
**Filename** | Pointer to **string** |  | [optional] 
**FilePath** | Pointer to **string** | Relative GOWA path under statics/media for local or S3 storage. Use file_url to fetch the file. | [optional] 
**FileUrl** | Pointer to **string** | Saved file URL under /statics. While any key is active, use the full signed URL with the same Authorization header. A Device API key needs whatsapp:read. Otherwise send Basic Auth when statics_require_auth is true. | [optional] 
**FileSize** | Pointer to **int32** |  | [optional] 

## Methods

### NewDownloadMessageMedia200ResponseResults

`func NewDownloadMessageMedia200ResponseResults() *DownloadMessageMedia200ResponseResults`

NewDownloadMessageMedia200ResponseResults instantiates a new DownloadMessageMedia200ResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDownloadMessageMedia200ResponseResultsWithDefaults

`func NewDownloadMessageMedia200ResponseResultsWithDefaults() *DownloadMessageMedia200ResponseResults`

NewDownloadMessageMedia200ResponseResultsWithDefaults instantiates a new DownloadMessageMedia200ResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *DownloadMessageMedia200ResponseResults) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DownloadMessageMedia200ResponseResults) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DownloadMessageMedia200ResponseResults) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DownloadMessageMedia200ResponseResults) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessageId

`func (o *DownloadMessageMedia200ResponseResults) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *DownloadMessageMedia200ResponseResults) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *DownloadMessageMedia200ResponseResults) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *DownloadMessageMedia200ResponseResults) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetMediaType

`func (o *DownloadMessageMedia200ResponseResults) GetMediaType() string`

GetMediaType returns the MediaType field if non-nil, zero value otherwise.

### GetMediaTypeOk

`func (o *DownloadMessageMedia200ResponseResults) GetMediaTypeOk() (*string, bool)`

GetMediaTypeOk returns a tuple with the MediaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaType

`func (o *DownloadMessageMedia200ResponseResults) SetMediaType(v string)`

SetMediaType sets MediaType field to given value.

### HasMediaType

`func (o *DownloadMessageMedia200ResponseResults) HasMediaType() bool`

HasMediaType returns a boolean if a field has been set.

### GetFilename

`func (o *DownloadMessageMedia200ResponseResults) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *DownloadMessageMedia200ResponseResults) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *DownloadMessageMedia200ResponseResults) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *DownloadMessageMedia200ResponseResults) HasFilename() bool`

HasFilename returns a boolean if a field has been set.

### GetFilePath

`func (o *DownloadMessageMedia200ResponseResults) GetFilePath() string`

GetFilePath returns the FilePath field if non-nil, zero value otherwise.

### GetFilePathOk

`func (o *DownloadMessageMedia200ResponseResults) GetFilePathOk() (*string, bool)`

GetFilePathOk returns a tuple with the FilePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilePath

`func (o *DownloadMessageMedia200ResponseResults) SetFilePath(v string)`

SetFilePath sets FilePath field to given value.

### HasFilePath

`func (o *DownloadMessageMedia200ResponseResults) HasFilePath() bool`

HasFilePath returns a boolean if a field has been set.

### GetFileUrl

`func (o *DownloadMessageMedia200ResponseResults) GetFileUrl() string`

GetFileUrl returns the FileUrl field if non-nil, zero value otherwise.

### GetFileUrlOk

`func (o *DownloadMessageMedia200ResponseResults) GetFileUrlOk() (*string, bool)`

GetFileUrlOk returns a tuple with the FileUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileUrl

`func (o *DownloadMessageMedia200ResponseResults) SetFileUrl(v string)`

SetFileUrl sets FileUrl field to given value.

### HasFileUrl

`func (o *DownloadMessageMedia200ResponseResults) HasFileUrl() bool`

HasFileUrl returns a boolean if a field has been set.

### GetFileSize

`func (o *DownloadMessageMedia200ResponseResults) GetFileSize() int32`

GetFileSize returns the FileSize field if non-nil, zero value otherwise.

### GetFileSizeOk

`func (o *DownloadMessageMedia200ResponseResults) GetFileSizeOk() (*int32, bool)`

GetFileSizeOk returns a tuple with the FileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSize

`func (o *DownloadMessageMedia200ResponseResults) SetFileSize(v int32)`

SetFileSize sets FileSize field to given value.

### HasFileSize

`func (o *DownloadMessageMedia200ResponseResults) HasFileSize() bool`

HasFileSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


