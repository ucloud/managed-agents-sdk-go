# \SkillsAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSkill**](SkillsAPI.md#CreateSkill) | **Post** /v1/skills | 上传 Skill
[**CreateSkillVersion**](SkillsAPI.md#CreateSkillVersion) | **Post** /v1/skills/{id}/versions | 创建 Skill 新版本
[**DeleteSkill**](SkillsAPI.md#DeleteSkill) | **Delete** /v1/skills/{id} | 删除 Skill
[**DownloadSkillVersion**](SkillsAPI.md#DownloadSkillVersion) | **Get** /v1/skills/{id}/versions/{version}/content | 下载指定版本的 Skill
[**GetSkill**](SkillsAPI.md#GetSkill) | **Get** /v1/skills/{id} | 查询 Skill 详情
[**GetSkillVersion**](SkillsAPI.md#GetSkillVersion) | **Get** /v1/skills/{id}/versions/{version} | 查询指定版本的 Skill
[**ImportGithubSkills**](SkillsAPI.md#ImportGithubSkills) | **Post** /v1/skills/github/import | 导入 GitHub Skill
[**ListSkillAgents**](SkillsAPI.md#ListSkillAgents) | **Get** /v1/skills/{id}/agents | 查询使用 Skill 的 Agent
[**ListSkillVersions**](SkillsAPI.md#ListSkillVersions) | **Get** /v1/skills/{id}/versions | 查询 Skill 版本列表
[**ListSkills**](SkillsAPI.md#ListSkills) | **Get** /v1/skills | 查询 Skill 列表
[**RollbackSkill**](SkillsAPI.md#RollbackSkill) | **Post** /v1/skills/{id}/rollback | 回滚 Skill
[**ScanGithubSkills**](SkillsAPI.md#ScanGithubSkills) | **Post** /v1/skills/github/scan | 扫描 GitHub Skill
[**UpdateSkill**](SkillsAPI.md#UpdateSkill) | **Post** /v1/skills/{id} | 更新 Skill 设置



## CreateSkill

> ResponseSkillWrite CreateSkill(ctx).File(file).IdempotencyKey(idempotencyKey).DisplayTitle(displayTitle).ProtectionEnabled(protectionEnabled).Execute()

上传 Skill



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
	file := os.NewFile(1234, "some_file") // *os.File | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)
	displayTitle := "displayTitle_example" // string |  (optional)
	protectionEnabled := "protectionEnabled_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.CreateSkill(context.Background()).File(file).IdempotencyKey(idempotencyKey).DisplayTitle(displayTitle).ProtectionEnabled(protectionEnabled).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.CreateSkill``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSkill`: ResponseSkillWrite
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.CreateSkill`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSkillRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | ***os.File** |  | 
 **idempotencyKey** | **string** |  | 
 **displayTitle** | **string** |  | 
 **protectionEnabled** | **string** |  | 

### Return type

[**ResponseSkillWrite**](ResponseSkillWrite.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSkillVersion

> ResponseSkillWrite CreateSkillVersion(ctx, id).File(file).IdempotencyKey(idempotencyKey).DisplayTitle(displayTitle).ProtectionEnabled(protectionEnabled).Execute()

创建 Skill 新版本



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
	id := "id_example" // string | 
	file := os.NewFile(1234, "some_file") // *os.File | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)
	displayTitle := "displayTitle_example" // string |  (optional)
	protectionEnabled := "protectionEnabled_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.CreateSkillVersion(context.Background(), id).File(file).IdempotencyKey(idempotencyKey).DisplayTitle(displayTitle).ProtectionEnabled(protectionEnabled).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.CreateSkillVersion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSkillVersion`: ResponseSkillWrite
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.CreateSkillVersion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateSkillVersionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **file** | ***os.File** |  | 
 **idempotencyKey** | **string** |  | 
 **displayTitle** | **string** |  | 
 **protectionEnabled** | **string** |  | 

### Return type

[**ResponseSkillWrite**](ResponseSkillWrite.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteSkill

> ResponseSkillDeleted DeleteSkill(ctx, id).IdempotencyKey(idempotencyKey).Execute()

删除 Skill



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
	id := "id_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.DeleteSkill(context.Background(), id).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.DeleteSkill``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSkill`: ResponseSkillDeleted
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.DeleteSkill`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSkillRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseSkillDeleted**](ResponseSkillDeleted.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadSkillVersion

> *os.File DownloadSkillVersion(ctx, id, version).Execute()

下载指定版本的 Skill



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
	id := "id_example" // string | 
	version := "version_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.DownloadSkillVersion(context.Background(), id, version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.DownloadSkillVersion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadSkillVersion`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.DownloadSkillVersion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 
**version** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadSkillVersionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[***os.File**](*os.File.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/zip, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSkill

> ResponseSkillDetail GetSkill(ctx, id).Execute()

查询 Skill 详情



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
	id := "id_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.GetSkill(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.GetSkill``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSkill`: ResponseSkillDetail
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.GetSkill`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSkillRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseSkillDetail**](ResponseSkillDetail.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSkillVersion

> ResponseSkillVersionContent GetSkillVersion(ctx, id, version).Execute()

查询指定版本的 Skill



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
	id := "id_example" // string | 
	version := "version_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.GetSkillVersion(context.Background(), id, version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.GetSkillVersion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSkillVersion`: ResponseSkillVersionContent
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.GetSkillVersion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 
**version** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSkillVersionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ResponseSkillVersionContent**](ResponseSkillVersionContent.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ImportGithubSkills

> ResponseGithubImport ImportGithubSkills(ctx).RequestImportGithubSkillsApi(requestImportGithubSkillsApi).IdempotencyKey(idempotencyKey).Execute()

导入 GitHub Skill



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
	requestImportGithubSkillsApi := *openapiclient.NewRequestImportGithubSkillsApi(*openapiclient.NewRequestImportGithubSkillsApiRepo("Owner_example", "Repo_example", "CommitSha_example"), []openapiclient.RequestImportGithubSkillsApiSelectedInner{*openapiclient.NewRequestImportGithubSkillsApiSelectedInner("Path_example")}) // RequestImportGithubSkillsApi | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.ImportGithubSkills(context.Background()).RequestImportGithubSkillsApi(requestImportGithubSkillsApi).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.ImportGithubSkills``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImportGithubSkills`: ResponseGithubImport
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.ImportGithubSkills`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiImportGithubSkillsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestImportGithubSkillsApi** | [**RequestImportGithubSkillsApi**](RequestImportGithubSkillsApi.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseGithubImport**](ResponseGithubImport.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSkillAgents

> ResponseSkillAgentList ListSkillAgents(ctx, id).Execute()

查询使用 Skill 的 Agent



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
	id := "id_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.ListSkillAgents(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.ListSkillAgents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSkillAgents`: ResponseSkillAgentList
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.ListSkillAgents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListSkillAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseSkillAgentList**](ResponseSkillAgentList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSkillVersions

> ResponseSkillVersionList ListSkillVersions(ctx, id).Limit(limit).Page(page).Execute()

查询 Skill 版本列表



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
	id := "id_example" // string | 
	limit := int64(56) // int64 |  (optional) (default to 20)
	page := "page_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.ListSkillVersions(context.Background(), id).Limit(limit).Page(page).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.ListSkillVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSkillVersions`: ResponseSkillVersionList
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.ListSkillVersions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListSkillVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 

### Return type

[**ResponseSkillVersionList**](ResponseSkillVersionList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSkills

> ResponseSkillList ListSkills(ctx).Limit(limit).Page(page).Source(source).Offset(offset).Q(q).Order(order).Execute()

查询 Skill 列表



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
	limit := int64(56) // int64 |  (optional) (default to 20)
	page := "page_example" // string |  (optional)
	source := "source_example" // string |  (optional) (default to "custom")
	offset := int64(56) // int64 |  (optional)
	q := "q_example" // string |  (optional)
	order := "order_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.ListSkills(context.Background()).Limit(limit).Page(page).Source(source).Offset(offset).Q(q).Order(order).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.ListSkills``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSkills`: ResponseSkillList
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.ListSkills`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSkillsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 
 **source** | **string** |  | [default to &quot;custom&quot;]
 **offset** | **int64** |  | 
 **q** | **string** |  | 
 **order** | **string** |  | 

### Return type

[**ResponseSkillList**](ResponseSkillList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RollbackSkill

> ResponseSkillRollback RollbackSkill(ctx, id).RequestRollbackSkillApi(requestRollbackSkillApi).IdempotencyKey(idempotencyKey).Execute()

回滚 Skill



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
	id := "id_example" // string | 
	requestRollbackSkillApi := *openapiclient.NewRequestRollbackSkillApi("Version_example") // RequestRollbackSkillApi | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.RollbackSkill(context.Background(), id).RequestRollbackSkillApi(requestRollbackSkillApi).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.RollbackSkill``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RollbackSkill`: ResponseSkillRollback
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.RollbackSkill`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiRollbackSkillRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requestRollbackSkillApi** | [**RequestRollbackSkillApi**](RequestRollbackSkillApi.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseSkillRollback**](ResponseSkillRollback.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScanGithubSkills

> ResponseGithubScan ScanGithubSkills(ctx).RequestScanGithubSkillsApi(requestScanGithubSkillsApi).Execute()

扫描 GitHub Skill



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
	requestScanGithubSkillsApi := *openapiclient.NewRequestScanGithubSkillsApi("Input_example") // RequestScanGithubSkillsApi | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.ScanGithubSkills(context.Background()).RequestScanGithubSkillsApi(requestScanGithubSkillsApi).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.ScanGithubSkills``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScanGithubSkills`: ResponseGithubScan
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.ScanGithubSkills`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiScanGithubSkillsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestScanGithubSkillsApi** | [**RequestScanGithubSkillsApi**](RequestScanGithubSkillsApi.md) |  | 

### Return type

[**ResponseGithubScan**](ResponseGithubScan.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateSkill

> ResponseSkillDetail UpdateSkill(ctx, id).IdempotencyKey(idempotencyKey).UpdateSkillRequest(updateSkillRequest).Execute()

更新 Skill 设置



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
	id := "id_example" // string | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)
	updateSkillRequest := *openapiclient.NewUpdateSkillRequest() // UpdateSkillRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SkillsAPI.UpdateSkill(context.Background(), id).IdempotencyKey(idempotencyKey).UpdateSkillRequest(updateSkillRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SkillsAPI.UpdateSkill``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSkill`: ResponseSkillDetail
	fmt.Fprintf(os.Stdout, "Response from `SkillsAPI.UpdateSkill`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSkillRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** |  | 
 **updateSkillRequest** | [**UpdateSkillRequest**](UpdateSkillRequest.md) |  | 

### Return type

[**ResponseSkillDetail**](ResponseSkillDetail.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

