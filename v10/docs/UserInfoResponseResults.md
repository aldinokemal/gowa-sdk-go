# UserInfoResponseResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ResolvedPhone** | Pointer to **string** | Phone number without the JID suffix when GOWA resolves a contact LID | [optional] 
**ResolvedLid** | Pointer to **string** | Contact LID when a mapping is available | [optional] 
**Data** | [**[]UserInfoResponseResultsDataInner**](UserInfoResponseResultsDataInner.md) |  | 

## Methods

### NewUserInfoResponseResults

`func NewUserInfoResponseResults(data []UserInfoResponseResultsDataInner, ) *UserInfoResponseResults`

NewUserInfoResponseResults instantiates a new UserInfoResponseResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserInfoResponseResultsWithDefaults

`func NewUserInfoResponseResultsWithDefaults() *UserInfoResponseResults`

NewUserInfoResponseResultsWithDefaults instantiates a new UserInfoResponseResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResolvedPhone

`func (o *UserInfoResponseResults) GetResolvedPhone() string`

GetResolvedPhone returns the ResolvedPhone field if non-nil, zero value otherwise.

### GetResolvedPhoneOk

`func (o *UserInfoResponseResults) GetResolvedPhoneOk() (*string, bool)`

GetResolvedPhoneOk returns a tuple with the ResolvedPhone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvedPhone

`func (o *UserInfoResponseResults) SetResolvedPhone(v string)`

SetResolvedPhone sets ResolvedPhone field to given value.

### HasResolvedPhone

`func (o *UserInfoResponseResults) HasResolvedPhone() bool`

HasResolvedPhone returns a boolean if a field has been set.

### GetResolvedLid

`func (o *UserInfoResponseResults) GetResolvedLid() string`

GetResolvedLid returns the ResolvedLid field if non-nil, zero value otherwise.

### GetResolvedLidOk

`func (o *UserInfoResponseResults) GetResolvedLidOk() (*string, bool)`

GetResolvedLidOk returns a tuple with the ResolvedLid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvedLid

`func (o *UserInfoResponseResults) SetResolvedLid(v string)`

SetResolvedLid sets ResolvedLid field to given value.

### HasResolvedLid

`func (o *UserInfoResponseResults) HasResolvedLid() bool`

HasResolvedLid returns a boolean if a field has been set.

### GetData

`func (o *UserInfoResponseResults) GetData() []UserInfoResponseResultsDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UserInfoResponseResults) GetDataOk() (*[]UserInfoResponseResultsDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UserInfoResponseResults) SetData(v []UserInfoResponseResultsDataInner)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


