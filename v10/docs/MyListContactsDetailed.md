# MyListContactsDetailed

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jid** | **string** | Contact-store key (&#x60;@s.whatsapp.net&#x60; or &#x60;@lid&#x60;), without device part. | 
**Lid** | Pointer to **string** | LID mapped from the phone-number JID by the device&#39;s LID store; omitted when unknown. | [optional] 
**FullName** | Pointer to **string** | Name saved in the address book; omitted when blank. | [optional] 
**FirstName** | Pointer to **string** | First name from the address book; omitted when blank. | [optional] 
**PushName** | Pointer to **string** | The contact&#39;s own WhatsApp push name; omitted when blank. | [optional] 
**BusinessName** | Pointer to **string** | Verified business name; omitted when blank. | [optional] 

## Methods

### NewMyListContactsDetailed

`func NewMyListContactsDetailed(jid string, ) *MyListContactsDetailed`

NewMyListContactsDetailed instantiates a new MyListContactsDetailed object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMyListContactsDetailedWithDefaults

`func NewMyListContactsDetailedWithDefaults() *MyListContactsDetailed`

NewMyListContactsDetailedWithDefaults instantiates a new MyListContactsDetailed object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJid

`func (o *MyListContactsDetailed) GetJid() string`

GetJid returns the Jid field if non-nil, zero value otherwise.

### GetJidOk

`func (o *MyListContactsDetailed) GetJidOk() (*string, bool)`

GetJidOk returns a tuple with the Jid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJid

`func (o *MyListContactsDetailed) SetJid(v string)`

SetJid sets Jid field to given value.


### GetLid

`func (o *MyListContactsDetailed) GetLid() string`

GetLid returns the Lid field if non-nil, zero value otherwise.

### GetLidOk

`func (o *MyListContactsDetailed) GetLidOk() (*string, bool)`

GetLidOk returns a tuple with the Lid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLid

`func (o *MyListContactsDetailed) SetLid(v string)`

SetLid sets Lid field to given value.

### HasLid

`func (o *MyListContactsDetailed) HasLid() bool`

HasLid returns a boolean if a field has been set.

### GetFullName

`func (o *MyListContactsDetailed) GetFullName() string`

GetFullName returns the FullName field if non-nil, zero value otherwise.

### GetFullNameOk

`func (o *MyListContactsDetailed) GetFullNameOk() (*string, bool)`

GetFullNameOk returns a tuple with the FullName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullName

`func (o *MyListContactsDetailed) SetFullName(v string)`

SetFullName sets FullName field to given value.

### HasFullName

`func (o *MyListContactsDetailed) HasFullName() bool`

HasFullName returns a boolean if a field has been set.

### GetFirstName

`func (o *MyListContactsDetailed) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *MyListContactsDetailed) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *MyListContactsDetailed) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *MyListContactsDetailed) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetPushName

`func (o *MyListContactsDetailed) GetPushName() string`

GetPushName returns the PushName field if non-nil, zero value otherwise.

### GetPushNameOk

`func (o *MyListContactsDetailed) GetPushNameOk() (*string, bool)`

GetPushNameOk returns a tuple with the PushName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushName

`func (o *MyListContactsDetailed) SetPushName(v string)`

SetPushName sets PushName field to given value.

### HasPushName

`func (o *MyListContactsDetailed) HasPushName() bool`

HasPushName returns a boolean if a field has been set.

### GetBusinessName

`func (o *MyListContactsDetailed) GetBusinessName() string`

GetBusinessName returns the BusinessName field if non-nil, zero value otherwise.

### GetBusinessNameOk

`func (o *MyListContactsDetailed) GetBusinessNameOk() (*string, bool)`

GetBusinessNameOk returns a tuple with the BusinessName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessName

`func (o *MyListContactsDetailed) SetBusinessName(v string)`

SetBusinessName sets BusinessName field to given value.

### HasBusinessName

`func (o *MyListContactsDetailed) HasBusinessName() bool`

HasBusinessName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


