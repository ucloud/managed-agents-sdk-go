# EventSessionErrorError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Code** | Pointer to **string** |  | [optional] 
**Message** | **string** |  | 
**RetryStatus** | [**EventSessionErrorErrorRetryStatus**](EventSessionErrorErrorRetryStatus.md) |  | 
**McpServerName** | Pointer to **string** |  | [optional] 
**Details** | Pointer to **map[string]interface{}** |  | [optional] 

## Methods

### NewEventSessionErrorError

`func NewEventSessionErrorError(type_ string, message string, retryStatus EventSessionErrorErrorRetryStatus, ) *EventSessionErrorError`

NewEventSessionErrorError instantiates a new EventSessionErrorError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventSessionErrorErrorWithDefaults

`func NewEventSessionErrorErrorWithDefaults() *EventSessionErrorError`

NewEventSessionErrorErrorWithDefaults instantiates a new EventSessionErrorError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventSessionErrorError) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventSessionErrorError) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventSessionErrorError) SetType(v string)`

SetType sets Type field to given value.


### GetCode

`func (o *EventSessionErrorError) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *EventSessionErrorError) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *EventSessionErrorError) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *EventSessionErrorError) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *EventSessionErrorError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *EventSessionErrorError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *EventSessionErrorError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetRetryStatus

`func (o *EventSessionErrorError) GetRetryStatus() EventSessionErrorErrorRetryStatus`

GetRetryStatus returns the RetryStatus field if non-nil, zero value otherwise.

### GetRetryStatusOk

`func (o *EventSessionErrorError) GetRetryStatusOk() (*EventSessionErrorErrorRetryStatus, bool)`

GetRetryStatusOk returns a tuple with the RetryStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryStatus

`func (o *EventSessionErrorError) SetRetryStatus(v EventSessionErrorErrorRetryStatus)`

SetRetryStatus sets RetryStatus field to given value.


### GetMcpServerName

`func (o *EventSessionErrorError) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *EventSessionErrorError) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *EventSessionErrorError) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.

### HasMcpServerName

`func (o *EventSessionErrorError) HasMcpServerName() bool`

HasMcpServerName returns a boolean if a field has been set.

### GetDetails

`func (o *EventSessionErrorError) GetDetails() map[string]*interface{}`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *EventSessionErrorError) GetDetailsOk() (*map[string]*interface{}, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *EventSessionErrorError) SetDetails(v map[string]*interface{})`

SetDetails sets Details field to given value.

### HasDetails

`func (o *EventSessionErrorError) HasDetails() bool`

HasDetails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


