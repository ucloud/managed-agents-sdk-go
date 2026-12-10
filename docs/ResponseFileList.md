# ResponseFileList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseFileListDataInner**](ResponseFileListDataInner.md) |  | 
**HasMore** | **bool** |  | 
**FirstId** | **NullableString** |  | 
**LastId** | **NullableString** |  | 
**TotalCount** | **int64** |  | 

## Methods

### NewResponseFileList

`func NewResponseFileList(data []ResponseFileListDataInner, hasMore bool, firstId NullableString, lastId NullableString, totalCount int64, ) *ResponseFileList`

NewResponseFileList instantiates a new ResponseFileList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseFileListWithDefaults

`func NewResponseFileListWithDefaults() *ResponseFileList`

NewResponseFileListWithDefaults instantiates a new ResponseFileList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseFileList) GetData() []ResponseFileListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseFileList) GetDataOk() (*[]ResponseFileListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseFileList) SetData(v []ResponseFileListDataInner)`

SetData sets Data field to given value.


### GetHasMore

`func (o *ResponseFileList) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *ResponseFileList) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *ResponseFileList) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetFirstId

`func (o *ResponseFileList) GetFirstId() string`

GetFirstId returns the FirstId field if non-nil, zero value otherwise.

### GetFirstIdOk

`func (o *ResponseFileList) GetFirstIdOk() (*string, bool)`

GetFirstIdOk returns a tuple with the FirstId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstId

`func (o *ResponseFileList) SetFirstId(v string)`

SetFirstId sets FirstId field to given value.


### SetFirstIdNil

`func (o *ResponseFileList) SetFirstIdNil(b bool)`

 SetFirstIdNil sets the value for FirstId to be an explicit nil

### UnsetFirstId
`func (o *ResponseFileList) UnsetFirstId()`

UnsetFirstId ensures that no value is present for FirstId, not even an explicit nil
### GetLastId

`func (o *ResponseFileList) GetLastId() string`

GetLastId returns the LastId field if non-nil, zero value otherwise.

### GetLastIdOk

`func (o *ResponseFileList) GetLastIdOk() (*string, bool)`

GetLastIdOk returns a tuple with the LastId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastId

`func (o *ResponseFileList) SetLastId(v string)`

SetLastId sets LastId field to given value.


### SetLastIdNil

`func (o *ResponseFileList) SetLastIdNil(b bool)`

 SetLastIdNil sets the value for LastId to be an explicit nil

### UnsetLastId
`func (o *ResponseFileList) UnsetLastId()`

UnsetLastId ensures that no value is present for LastId, not even an explicit nil
### GetTotalCount

`func (o *ResponseFileList) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ResponseFileList) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ResponseFileList) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


