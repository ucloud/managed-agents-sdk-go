# \FilesAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteFile**](FilesAPI.md#DeleteFile) | **Delete** /v1/files/{id} | 删除文件
[**DownloadFile**](FilesAPI.md#DownloadFile) | **Get** /v1/files/{id}/content | 下载文件
[**GetFile**](FilesAPI.md#GetFile) | **Get** /v1/files/{id} | 查询文件详情
[**GetFileUsage**](FilesAPI.md#GetFileUsage) | **Get** /v1/files/usage | 查询文件存储用量
[**ImportFile**](FilesAPI.md#ImportFile) | **Post** /v1/files/import | 从项目存储导入文件
[**ListFiles**](FilesAPI.md#ListFiles) | **Get** /v1/files | 查询文件列表
[**RetryFileExport**](FilesAPI.md#RetryFileExport) | **Post** /v1/files/{id}/export | 重试文件导出
[**UploadFile**](FilesAPI.md#UploadFile) | **Post** /v1/files | 上传文件



## DeleteFile

> ResponseFileDeleted DeleteFile(ctx, id).Execute()

删除文件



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
	resp, r, err := apiClient.FilesAPI.DeleteFile(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.DeleteFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteFile`: ResponseFileDeleted
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.DeleteFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseFileDeleted**](ResponseFileDeleted.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadFile

> *os.File DownloadFile(ctx, id).Execute()

下载文件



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
	resp, r, err := apiClient.FilesAPI.DownloadFile(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.DownloadFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadFile`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.DownloadFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[***os.File**](*os.File.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFile

> ResponseFile GetFile(ctx, id).Execute()

查询文件详情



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
	resp, r, err := apiClient.FilesAPI.GetFile(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.GetFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFile`: ResponseFile
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.GetFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseFile**](ResponseFile.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFileUsage

> ResponseFileUsage GetFileUsage(ctx).Execute()

查询文件存储用量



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
	resp, r, err := apiClient.FilesAPI.GetFileUsage(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.GetFileUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFileUsage`: ResponseFileUsage
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.GetFileUsage`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetFileUsageRequest struct via the builder pattern


### Return type

[**ResponseFileUsage**](ResponseFileUsage.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ImportFile

> ResponseFile ImportFile(ctx).RequestFileImport(requestFileImport).IdempotencyKey(idempotencyKey).Execute()

从项目存储导入文件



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
	requestFileImport := *openapiclient.NewRequestFileImport("StorageBindingId_example", "Path_example") // RequestFileImport | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FilesAPI.ImportFile(context.Background()).RequestFileImport(requestFileImport).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.ImportFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImportFile`: ResponseFile
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.ImportFile`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiImportFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestFileImport** | [**RequestFileImport**](RequestFileImport.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseFile**](ResponseFile.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFiles

> ResponseFileList ListFiles(ctx).Limit(limit).ScopeId(scopeId).AfterId(afterId).OwnKey(ownKey).Offset(offset).Q(q).Order(order).Origin(origin).Execute()

查询文件列表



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
	scopeId := "scopeId_example" // string |  (optional)
	afterId := "afterId_example" // string |  (optional)
	ownKey := "ownKey_example" // string |  (optional) (default to "false")
	offset := int64(56) // int64 |  (optional)
	q := "q_example" // string |  (optional)
	order := "order_example" // string |  (optional)
	origin := "origin_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FilesAPI.ListFiles(context.Background()).Limit(limit).ScopeId(scopeId).AfterId(afterId).OwnKey(ownKey).Offset(offset).Q(q).Order(order).Origin(origin).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.ListFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFiles`: ResponseFileList
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.ListFiles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int64** |  | [default to 20]
 **scopeId** | **string** |  | 
 **afterId** | **string** |  | 
 **ownKey** | **string** |  | [default to &quot;false&quot;]
 **offset** | **int64** |  | 
 **q** | **string** |  | 
 **order** | **string** |  | 
 **origin** | **string** |  | 

### Return type

[**ResponseFileList**](ResponseFileList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RetryFileExport

> ResponseFile RetryFileExport(ctx, id).Execute()

重试文件导出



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
	resp, r, err := apiClient.FilesAPI.RetryFileExport(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.RetryFileExport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RetryFileExport`: ResponseFile
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.RetryFileExport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiRetryFileExportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseFile**](ResponseFile.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadFile

> ResponseFile UploadFile(ctx).File(file).IdempotencyKey(idempotencyKey).ExpiresInSeconds(expiresInSeconds).Execute()

上传文件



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
	expiresInSeconds := int64(56) // int64 | Omit for a file that does not expire (#544 D8). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FilesAPI.UploadFile(context.Background()).File(file).IdempotencyKey(idempotencyKey).ExpiresInSeconds(expiresInSeconds).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FilesAPI.UploadFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadFile`: ResponseFile
	fmt.Fprintf(os.Stdout, "Response from `FilesAPI.UploadFile`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUploadFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | ***os.File** |  | 
 **idempotencyKey** | **string** |  | 
 **expiresInSeconds** | **int64** | Omit for a file that does not expire (#544 D8). | 

### Return type

[**ResponseFile**](ResponseFile.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

