# NewsletterMessagesResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]NewsletterMessage**](NewsletterMessage.md) |  | 
**NextBefore** | Pointer to **int64** | Smallest server_id in this nonempty page. Pass as before to continue. Omitted on an empty page. | [optional] 

## Methods

### NewNewsletterMessagesResponseResults

`func NewNewsletterMessagesResponseResults(data []NewsletterMessage, ) *NewsletterMessagesResponseResults`

NewNewsletterMessagesResponseResults instantiates a new NewsletterMessagesResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterMessagesResponseResultsWithDefaults

`func NewNewsletterMessagesResponseResultsWithDefaults() *NewsletterMessagesResponseResults`

NewNewsletterMessagesResponseResultsWithDefaults instantiates a new NewsletterMessagesResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *NewsletterMessagesResponseResults) GetData() []NewsletterMessage`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *NewsletterMessagesResponseResults) GetDataOk() (*[]NewsletterMessage, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *NewsletterMessagesResponseResults) SetData(v []NewsletterMessage)`

SetData sets Data field to given value.


### GetNextBefore

`func (o *NewsletterMessagesResponseResults) GetNextBefore() int64`

GetNextBefore returns the NextBefore field if non-nil, zero value otherwise.

### GetNextBeforeOk

`func (o *NewsletterMessagesResponseResults) GetNextBeforeOk() (*int64, bool)`

GetNextBeforeOk returns a tuple with the NextBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextBefore

`func (o *NewsletterMessagesResponseResults) SetNextBefore(v int64)`

SetNextBefore sets NextBefore field to given value.

### HasNextBefore

`func (o *NewsletterMessagesResponseResults) HasNextBefore() bool`

HasNextBefore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


