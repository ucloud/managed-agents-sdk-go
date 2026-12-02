# \ModelsAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListModels**](ModelsAPI.md#ListModels) | **Get** /v1/models | 查询模型列表



## ListModels

> ResponseModelList ListModels(ctx).IncludeUnavailable(includeUnavailable).Execute()

查询模型列表



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/ucloud/managed-agents-sdk-go/api"
)

func main() {
	includeUnavailable := "includeUnavailable_example" // string |  (optional) (default to "false")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ModelsAPI.ListModels(context.Background()).IncludeUnavailable(includeUnavailable).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ModelsAPI.ListModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListModels`: ResponseModelList
	fmt.Fprintf(os.Stdout, "Response from `ModelsAPI.ListModels`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **includeUnavailable** | **string** |  | [default to &quot;false&quot;]

### Return type

[**ResponseModelList**](ResponseModelList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

