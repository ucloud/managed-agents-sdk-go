# \McpPresetsAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListMcpPresets**](McpPresetsAPI.md#ListMcpPresets) | **Get** /v1/mcp_presets | 查询 MCP 连接模板



## ListMcpPresets

> ResponseMcpPresetList ListMcpPresets(ctx).Execute()

查询 MCP 连接模板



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.McpPresetsAPI.ListMcpPresets(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `McpPresetsAPI.ListMcpPresets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMcpPresets`: ResponseMcpPresetList
	fmt.Fprintf(os.Stdout, "Response from `McpPresetsAPI.ListMcpPresets`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListMcpPresetsRequest struct via the builder pattern


### Return type

[**ResponseMcpPresetList**](ResponseMcpPresetList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

