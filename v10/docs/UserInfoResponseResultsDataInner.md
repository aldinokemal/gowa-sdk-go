# UserInfoResponseResultsDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Chat name saved for the selected device, or an empty string | 
**VerifiedName** | **string** |  | 
**Status** | **string** |  | 
**PictureId** | **string** |  | 
**Devices** | [**[]UserInfoResponseResultsDataInnerDevicesInner**](UserInfoResponseResultsDataInnerDevicesInner.md) |  | 

## Methods

### NewUserInfoResponseResultsDataInner

`func NewUserInfoResponseResultsDataInner(name string, verifiedName string, status string, pictureId string, devices []UserInfoResponseResultsDataInnerDevicesInner, ) *UserInfoResponseResultsDataInner`

NewUserInfoResponseResultsDataInner instantiates a new UserInfoResponseResultsDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserInfoResponseResultsDataInnerWithDefaults

`func NewUserInfoResponseResultsDataInnerWithDefaults() *UserInfoResponseResultsDataInner`

NewUserInfoResponseResultsDataInnerWithDefaults instantiates a new UserInfoResponseResultsDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UserInfoResponseResultsDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UserInfoResponseResultsDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UserInfoResponseResultsDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetVerifiedName

`func (o *UserInfoResponseResultsDataInner) GetVerifiedName() string`

GetVerifiedName returns the VerifiedName field if non-nil, zero value otherwise.

### GetVerifiedNameOk

`func (o *UserInfoResponseResultsDataInner) GetVerifiedNameOk() (*string, bool)`

GetVerifiedNameOk returns a tuple with the VerifiedName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedName

`func (o *UserInfoResponseResultsDataInner) SetVerifiedName(v string)`

SetVerifiedName sets VerifiedName field to given value.


### GetStatus

`func (o *UserInfoResponseResultsDataInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UserInfoResponseResultsDataInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UserInfoResponseResultsDataInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetPictureId

`func (o *UserInfoResponseResultsDataInner) GetPictureId() string`

GetPictureId returns the PictureId field if non-nil, zero value otherwise.

### GetPictureIdOk

`func (o *UserInfoResponseResultsDataInner) GetPictureIdOk() (*string, bool)`

GetPictureIdOk returns a tuple with the PictureId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPictureId

`func (o *UserInfoResponseResultsDataInner) SetPictureId(v string)`

SetPictureId sets PictureId field to given value.


### GetDevices

`func (o *UserInfoResponseResultsDataInner) GetDevices() []UserInfoResponseResultsDataInnerDevicesInner`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *UserInfoResponseResultsDataInner) GetDevicesOk() (*[]UserInfoResponseResultsDataInnerDevicesInner, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *UserInfoResponseResultsDataInner) SetDevices(v []UserInfoResponseResultsDataInnerDevicesInner)`

SetDevices sets Devices field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


