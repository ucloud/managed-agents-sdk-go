# ResponseTurnError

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

### NewResponseTurnError

`func NewResponseTurnError(type_ string, message string, retryStatus EventSessionErrorErrorRetryStatus, ) *ResponseTurnError`

NewResponseTurnError instantiates a new ResponseTurnError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTurnErrorWithDefaults

`func NewResponseTurnErrorWithDefaults() *ResponseTurnError`

NewResponseTurnErrorWithDefaults instantiates a new ResponseTurnError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseTurnError) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseTurnError) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseTurnError) SetType(v string)`

SetType sets Type field to given value.


### GetCode

`func (o *ResponseTurnError) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *ResponseTurnError) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *ResponseTurnError) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *ResponseTurnError) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *ResponseTurnError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ResponseTurnError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ResponseTurnError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetRetryStatus

`func (o *ResponseTurnError) GetRetryStatus() EventSessionErrorErrorRetryStatus`

GetRetryStatus returns the RetryStatus field if non-nil, zero value otherwise.

### GetRetryStatusOk

`func (o *ResponseTurnError) GetRetryStatusOk() (*EventSessionErrorErrorRetryStatus, bool)`

GetRetryStatusOk returns a tuple with the RetryStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryStatus

`func (o *ResponseTurnError) SetRetryStatus(v EventSessionErrorErrorRetryStatus)`

SetRetryStatus sets RetryStatus field to given value.


### GetMcpServerName

`func (o *ResponseTurnError) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *ResponseTurnError) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *ResponseTurnError) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.

### HasMcpServerName

`func (o *ResponseTurnError) HasMcpServerName() bool`

HasMcpServerName returns a boolean if a field has been set.

### GetDetails

`func (o *ResponseTurnError) GetDetails() map[string]*interface{}`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *ResponseTurnError) GetDetailsOk() (*map[string]*interface{}, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *ResponseTurnError) SetDetails(v map[string]*interface{})`

SetDetails sets Details field to given value.

### HasDetails

`func (o *ResponseTurnError) HasDetails() bool`

HasDetails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


