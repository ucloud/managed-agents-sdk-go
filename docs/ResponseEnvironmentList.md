# ResponseEnvironmentList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseEnvironmentListDataInner**](ResponseEnvironmentListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 
**TotalCount** | **int64** |  | 

## Methods

### NewResponseEnvironmentList

`func NewResponseEnvironmentList(data []ResponseEnvironmentListDataInner, nextPage NullableString, totalCount int64, ) *ResponseEnvironmentList`

NewResponseEnvironmentList instantiates a new ResponseEnvironmentList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseEnvironmentListWithDefaults

`func NewResponseEnvironmentListWithDefaults() *ResponseEnvironmentList`

NewResponseEnvironmentListWithDefaults instantiates a new ResponseEnvironmentList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseEnvironmentList) GetData() []ResponseEnvironmentListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseEnvironmentList) GetDataOk() (*[]ResponseEnvironmentListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseEnvironmentList) SetData(v []ResponseEnvironmentListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseEnvironmentList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseEnvironmentList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseEnvironmentList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseEnvironmentList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseEnvironmentList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil
### GetTotalCount

`func (o *ResponseEnvironmentList) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ResponseEnvironmentList) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ResponseEnvironmentList) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


