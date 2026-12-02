# \UsageAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExportUsage**](UsageAPI.md#ExportUsage) | **Get** /v1/usage/export | 导出用量明细
[**GetUsage**](UsageAPI.md#GetUsage) | **Get** /v1/usage | 查询用量统计



## ExportUsage

> string ExportUsage(ctx).From(from).To(to).Interval(interval).GroupBy(groupBy).Scope(scope).Execute()

导出用量明细



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/ucloud/managed-agents-sdk-go/api"
)

func main() {
	from := time.Now() // time.Time |  (optional)
	to := time.Now() // time.Time |  (optional)
	interval := "interval_example" // string |  (optional) (default to "day")
	groupBy := "groupBy_example" // string |  (optional) (default to "none")
	scope := "scope_example" // string |  (optional) (default to "self")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageAPI.ExportUsage(context.Background()).From(from).To(to).Interval(interval).GroupBy(groupBy).Scope(scope).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageAPI.ExportUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExportUsage`: string
	fmt.Fprintf(os.Stdout, "Response from `UsageAPI.ExportUsage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiExportUsageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **time.Time** |  | 
 **to** | **time.Time** |  | 
 **interval** | **string** |  | [default to &quot;day&quot;]
 **groupBy** | **string** |  | [default to &quot;none&quot;]
 **scope** | **string** |  | [default to &quot;self&quot;]

### Return type

**string**

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/csv, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUsage

> ResponseUsage GetUsage(ctx).From(from).To(to).Interval(interval).GroupBy(groupBy).Scope(scope).Execute()

查询用量统计



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/ucloud/managed-agents-sdk-go/api"
)

func main() {
	from := time.Now() // time.Time |  (optional)
	to := time.Now() // time.Time |  (optional)
	interval := "interval_example" // string |  (optional) (default to "day")
	groupBy := "groupBy_example" // string |  (optional) (default to "none")
	scope := "scope_example" // string |  (optional) (default to "self")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageAPI.GetUsage(context.Background()).From(from).To(to).Interval(interval).GroupBy(groupBy).Scope(scope).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageAPI.GetUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUsage`: ResponseUsage
	fmt.Fprintf(os.Stdout, "Response from `UsageAPI.GetUsage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetUsageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **time.Time** |  | 
 **to** | **time.Time** |  | 
 **interval** | **string** |  | [default to &quot;day&quot;]
 **groupBy** | **string** |  | [default to &quot;none&quot;]
 **scope** | **string** |  | [default to &quot;self&quot;]

### Return type

[**ResponseUsage**](ResponseUsage.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

