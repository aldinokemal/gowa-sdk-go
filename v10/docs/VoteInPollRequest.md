# VoteInPollRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** |  | 
**Options** | **[]string** | Exact option names, up to the poll selection limit. An empty array withdraws the vote. | 

## Methods

### NewVoteInPollRequest

`func NewVoteInPollRequest(phone string, options []string, ) *VoteInPollRequest`

NewVoteInPollRequest instantiates a new VoteInPollRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoteInPollRequestWithDefaults

`func NewVoteInPollRequestWithDefaults() *VoteInPollRequest`

NewVoteInPollRequestWithDefaults instantiates a new VoteInPollRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *VoteInPollRequest) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *VoteInPollRequest) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *VoteInPollRequest) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetOptions

`func (o *VoteInPollRequest) GetOptions() []string`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *VoteInPollRequest) GetOptionsOk() (*[]string, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *VoteInPollRequest) SetOptions(v []string)`

SetOptions sets Options field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


