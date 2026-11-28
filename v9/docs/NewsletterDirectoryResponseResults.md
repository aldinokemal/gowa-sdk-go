# NewsletterDirectoryResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]Newsletter**](Newsletter.md) |  | [optional] 
**NextCursor** | Pointer to **string** |  | [optional] 
**HasMore** | Pointer to **bool** |  | [optional] 

## Methods

### NewNewsletterDirectoryResponseResults

`func NewNewsletterDirectoryResponseResults() *NewsletterDirectoryResponseResults`

NewNewsletterDirectoryResponseResults instantiates a new NewsletterDirectoryResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterDirectoryResponseResultsWithDefaults

`func NewNewsletterDirectoryResponseResultsWithDefaults() *NewsletterDirectoryResponseResults`

NewNewsletterDirectoryResponseResultsWithDefaults instantiates a new NewsletterDirectoryResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *NewsletterDirectoryResponseResults) GetData() []Newsletter`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *NewsletterDirectoryResponseResults) GetDataOk() (*[]Newsletter, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *NewsletterDirectoryResponseResults) SetData(v []Newsletter)`

SetData sets Data field to given value.

### HasData

`func (o *NewsletterDirectoryResponseResults) HasData() bool`

HasData returns a boolean if a field has been set.

### GetNextCursor

`func (o *NewsletterDirectoryResponseResults) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *NewsletterDirectoryResponseResults) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *NewsletterDirectoryResponseResults) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *NewsletterDirectoryResponseResults) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.

### GetHasMore

`func (o *NewsletterDirectoryResponseResults) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *NewsletterDirectoryResponseResults) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *NewsletterDirectoryResponseResults) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.

### HasHasMore

`func (o *NewsletterDirectoryResponseResults) HasHasMore() bool`

HasHasMore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


