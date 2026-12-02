# \McpProbeAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ProbeMcp**](McpProbeAPI.md#ProbeMcp) | **Post** /v1/mcp_probe | 探测 MCP 服务



## ProbeMcp

> ResponseMcpProbe ProbeMcp(ctx).RequestMcpUserProbe(requestMcpUserProbe).Execute()

探测 MCP 服务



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
	requestMcpUserProbe := *openapiclient.NewRequestMcpUserProbe("Url_example") // RequestMcpUserProbe | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.McpProbeAPI.ProbeMcp(context.Background()).RequestMcpUserProbe(requestMcpUserProbe).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `McpProbeAPI.ProbeMcp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProbeMcp`: ResponseMcpProbe
	fmt.Fprintf(os.Stdout, "Response from `McpProbeAPI.ProbeMcp`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiProbeMcpRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestMcpUserProbe** | [**RequestMcpUserProbe**](RequestMcpUserProbe.md) |  | 

### Return type

[**ResponseMcpProbe**](ResponseMcpProbe.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

