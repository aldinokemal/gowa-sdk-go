# PasskeyStatusResponseResultsChallenge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Challenge** | Pointer to **string** |  | [optional] 
**Timeout** | Pointer to **int32** |  | [optional] 
**RpId** | Pointer to **string** |  | [optional] 
**AllowCredentials** | Pointer to [**[]PasskeyStatusResponseResultsChallengeAllowCredentialsInner**](PasskeyStatusResponseResultsChallengeAllowCredentialsInner.md) |  | [optional] 
**UserVerification** | Pointer to **string** |  | [optional] 

## Methods

### NewPasskeyStatusResponseResultsChallenge

`func NewPasskeyStatusResponseResultsChallenge() *PasskeyStatusResponseResultsChallenge`

NewPasskeyStatusResponseResultsChallenge instantiates a new PasskeyStatusResponseResultsChallenge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPasskeyStatusResponseResultsChallengeWithDefaults

`func NewPasskeyStatusResponseResultsChallengeWithDefaults() *PasskeyStatusResponseResultsChallenge`

NewPasskeyStatusResponseResultsChallengeWithDefaults instantiates a new PasskeyStatusResponseResultsChallenge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChallenge

`func (o *PasskeyStatusResponseResultsChallenge) GetChallenge() string`

GetChallenge returns the Challenge field if non-nil, zero value otherwise.

### GetChallengeOk

`func (o *PasskeyStatusResponseResultsChallenge) GetChallengeOk() (*string, bool)`

GetChallengeOk returns a tuple with the Challenge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChallenge

`func (o *PasskeyStatusResponseResultsChallenge) SetChallenge(v string)`

SetChallenge sets Challenge field to given value.

### HasChallenge

`func (o *PasskeyStatusResponseResultsChallenge) HasChallenge() bool`

HasChallenge returns a boolean if a field has been set.

### GetTimeout

`func (o *PasskeyStatusResponseResultsChallenge) GetTimeout() int32`

GetTimeout returns the Timeout field if non-nil, zero value otherwise.

### GetTimeoutOk

`func (o *PasskeyStatusResponseResultsChallenge) GetTimeoutOk() (*int32, bool)`

GetTimeoutOk returns a tuple with the Timeout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeout

`func (o *PasskeyStatusResponseResultsChallenge) SetTimeout(v int32)`

SetTimeout sets Timeout field to given value.

### HasTimeout

`func (o *PasskeyStatusResponseResultsChallenge) HasTimeout() bool`

HasTimeout returns a boolean if a field has been set.

### GetRpId

`func (o *PasskeyStatusResponseResultsChallenge) GetRpId() string`

GetRpId returns the RpId field if non-nil, zero value otherwise.

### GetRpIdOk

`func (o *PasskeyStatusResponseResultsChallenge) GetRpIdOk() (*string, bool)`

GetRpIdOk returns a tuple with the RpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRpId

`func (o *PasskeyStatusResponseResultsChallenge) SetRpId(v string)`

SetRpId sets RpId field to given value.

### HasRpId

`func (o *PasskeyStatusResponseResultsChallenge) HasRpId() bool`

HasRpId returns a boolean if a field has been set.

### GetAllowCredentials

`func (o *PasskeyStatusResponseResultsChallenge) GetAllowCredentials() []PasskeyStatusResponseResultsChallengeAllowCredentialsInner`

GetAllowCredentials returns the AllowCredentials field if non-nil, zero value otherwise.

### GetAllowCredentialsOk

`func (o *PasskeyStatusResponseResultsChallenge) GetAllowCredentialsOk() (*[]PasskeyStatusResponseResultsChallengeAllowCredentialsInner, bool)`

GetAllowCredentialsOk returns a tuple with the AllowCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowCredentials

`func (o *PasskeyStatusResponseResultsChallenge) SetAllowCredentials(v []PasskeyStatusResponseResultsChallengeAllowCredentialsInner)`

SetAllowCredentials sets AllowCredentials field to given value.

### HasAllowCredentials

`func (o *PasskeyStatusResponseResultsChallenge) HasAllowCredentials() bool`

HasAllowCredentials returns a boolean if a field has been set.

### GetUserVerification

`func (o *PasskeyStatusResponseResultsChallenge) GetUserVerification() string`

GetUserVerification returns the UserVerification field if non-nil, zero value otherwise.

### GetUserVerificationOk

`func (o *PasskeyStatusResponseResultsChallenge) GetUserVerificationOk() (*string, bool)`

GetUserVerificationOk returns a tuple with the UserVerification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserVerification

`func (o *PasskeyStatusResponseResultsChallenge) SetUserVerification(v string)`

SetUserVerification sets UserVerification field to given value.

### HasUserVerification

`func (o *PasskeyStatusResponseResultsChallenge) HasUserVerification() bool`

HasUserVerification returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


