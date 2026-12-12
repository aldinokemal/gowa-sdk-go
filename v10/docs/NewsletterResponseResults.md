# NewsletterResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pagination** | [**OffsetPagination**](OffsetPagination.md) |  | 
**Data** | [**[]Newsletter**](Newsletter.md) |  | 

## Methods

### NewNewsletterResponseResults

`func NewNewsletterResponseResults(pagination OffsetPagination, data []Newsletter, ) *NewsletterResponseResults`

NewNewsletterResponseResults instantiates a new NewsletterResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterResponseResultsWithDefaults

`func NewNewsletterResponseResultsWithDefaults() *NewsletterResponseResults`

NewNewsletterResponseResultsWithDefaults instantiates a new NewsletterResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPagination

`func (o *NewsletterResponseResults) GetPagination() OffsetPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *NewsletterResponseResults) GetPaginationOk() (*OffsetPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *NewsletterResponseResults) SetPagination(v OffsetPagination)`

SetPagination sets Pagination field to given value.


### GetData

`func (o *NewsletterResponseResults) GetData() []Newsletter`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *NewsletterResponseResults) GetDataOk() (*[]Newsletter, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *NewsletterResponseResults) SetData(v []Newsletter)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


