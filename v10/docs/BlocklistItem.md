# BlocklistItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lid** | **string** | Blocklist entry JID as identified by WhatsApp. This can be a phone JID. | 
**Pn** | Pointer to **string** | Phone JID when supplied by WhatsApp. | [optional] 
**Active** | **NullableBool** | True when WhatsApp explicitly marks the entry active. Null denotes unknown activity because whatsmeow maps both false and a missing attribute to false. Only true confirms an active block. | 

## Methods

### NewBlocklistItem

`func NewBlocklistItem(lid string, active NullableBool, ) *BlocklistItem`

NewBlocklistItem instantiates a new BlocklistItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBlocklistItemWithDefaults

`func NewBlocklistItemWithDefaults() *BlocklistItem`

NewBlocklistItemWithDefaults instantiates a new BlocklistItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLid

`func (o *BlocklistItem) GetLid() string`

GetLid returns the Lid field if non-nil, zero value otherwise.

### GetLidOk

`func (o *BlocklistItem) GetLidOk() (*string, bool)`

GetLidOk returns a tuple with the Lid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLid

`func (o *BlocklistItem) SetLid(v string)`

SetLid sets Lid field to given value.


### GetPn

`func (o *BlocklistItem) GetPn() string`

GetPn returns the Pn field if non-nil, zero value otherwise.

### GetPnOk

`func (o *BlocklistItem) GetPnOk() (*string, bool)`

GetPnOk returns a tuple with the Pn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPn

`func (o *BlocklistItem) SetPn(v string)`

SetPn sets Pn field to given value.

### HasPn

`func (o *BlocklistItem) HasPn() bool`

HasPn returns a boolean if a field has been set.

### GetActive

`func (o *BlocklistItem) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *BlocklistItem) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *BlocklistItem) SetActive(v bool)`

SetActive sets Active field to given value.


### SetActiveNil

`func (o *BlocklistItem) SetActiveNil(b bool)`

 SetActiveNil sets the value for Active to be an explicit nil

### UnsetActive
`func (o *BlocklistItem) UnsetActive()`

UnsetActive ensures that no value is present for Active, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


