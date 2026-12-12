# NewsletterMessageUpdatesResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]NewsletterMessage**](NewsletterMessage.md) |  | 
**NextAfter** | Pointer to **int64** | Largest server_id in this nonempty page. Pass as after with the original since filter to continue. Omitted on an empty page. | [optional] 

## Methods

### NewNewsletterMessageUpdatesResponseResults

`func NewNewsletterMessageUpdatesResponseResults(data []NewsletterMessage, ) *NewsletterMessageUpdatesResponseResults`

NewNewsletterMessageUpdatesResponseResults instantiates a new NewsletterMessageUpdatesResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterMessageUpdatesResponseResultsWithDefaults

`func NewNewsletterMessageUpdatesResponseResultsWithDefaults() *NewsletterMessageUpdatesResponseResults`

NewNewsletterMessageUpdatesResponseResultsWithDefaults instantiates a new NewsletterMessageUpdatesResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *NewsletterMessageUpdatesResponseResults) GetData() []NewsletterMessage`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *NewsletterMessageUpdatesResponseResults) GetDataOk() (*[]NewsletterMessage, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *NewsletterMessageUpdatesResponseResults) SetData(v []NewsletterMessage)`

SetData sets Data field to given value.


### GetNextAfter

`func (o *NewsletterMessageUpdatesResponseResults) GetNextAfter() int64`

GetNextAfter returns the NextAfter field if non-nil, zero value otherwise.

### GetNextAfterOk

`func (o *NewsletterMessageUpdatesResponseResults) GetNextAfterOk() (*int64, bool)`

GetNextAfterOk returns a tuple with the NextAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextAfter

`func (o *NewsletterMessageUpdatesResponseResults) SetNextAfter(v int64)`

SetNextAfter sets NextAfter field to given value.

### HasNextAfter

`func (o *NewsletterMessageUpdatesResponseResults) HasNextAfter() bool`

HasNextAfter returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


