# \StorageBindingsAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateStorageBinding**](StorageBindingsAPI.md#CreateStorageBinding) | **Post** /v1/storage_bindings | 创建 Storage
[**DeleteStorageBinding**](StorageBindingsAPI.md#DeleteStorageBinding) | **Delete** /v1/storage_bindings/{id} | 删除 Storage
[**GetStorageBinding**](StorageBindingsAPI.md#GetStorageBinding) | **Get** /v1/storage_bindings/{id} | 查询 Storage 详情
[**GetStorageBindingReferences**](StorageBindingsAPI.md#GetStorageBindingReferences) | **Get** /v1/storage_bindings/{id}/references | 查看 Storage 的引用关系
[**ListStorageBindings**](StorageBindingsAPI.md#ListStorageBindings) | **Get** /v1/storage_bindings | 查询 Storage 列表
[**ListStorageObjects**](StorageBindingsAPI.md#ListStorageObjects) | **Get** /v1/storage_bindings/{id}/objects | 浏览 Storage 中的对象
[**UpdateStorageBindingCredentials**](StorageBindingsAPI.md#UpdateStorageBindingCredentials) | **Post** /v1/storage_bindings/{id}/credentials | 更新 Storage 凭据



## CreateStorageBinding

> ResponseStorageBinding CreateStorageBinding(ctx).RequestStorageBindingCreate(requestStorageBindingCreate).IdempotencyKey(idempotencyKey).Execute()

创建 Storage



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
	requestStorageBindingCreate := *openapiclient.NewRequestStorageBindingCreate("Name_example", "Endpoint_example", "Bucket_example", "AccessKey_example", "SecretKey_example") // RequestStorageBindingCreate | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StorageBindingsAPI.CreateStorageBinding(context.Background()).RequestStorageBindingCreate(requestStorageBindingCreate).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.CreateStorageBinding``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStorageBinding`: ResponseStorageBinding
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.CreateStorageBinding`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateStorageBindingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestStorageBindingCreate** | [**RequestStorageBindingCreate**](RequestStorageBindingCreate.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseStorageBinding**](ResponseStorageBinding.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteStorageBinding

> ResponseStorageBindingDeleted DeleteStorageBinding(ctx, id).Execute()

删除 Storage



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
	resp, r, err := apiClient.StorageBindingsAPI.DeleteStorageBinding(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.DeleteStorageBinding``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteStorageBinding`: ResponseStorageBindingDeleted
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.DeleteStorageBinding`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteStorageBindingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseStorageBindingDeleted**](ResponseStorageBindingDeleted.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStorageBinding

> ResponseStorageBinding GetStorageBinding(ctx, id).Execute()

查询 Storage 详情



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
	resp, r, err := apiClient.StorageBindingsAPI.GetStorageBinding(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.GetStorageBinding``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStorageBinding`: ResponseStorageBinding
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.GetStorageBinding`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStorageBindingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseStorageBinding**](ResponseStorageBinding.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetStorageBindingReferences

> ResponseStorageBindingReferences GetStorageBindingReferences(ctx, id).Execute()

查看 Storage 的引用关系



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
	resp, r, err := apiClient.StorageBindingsAPI.GetStorageBindingReferences(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.GetStorageBindingReferences``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetStorageBindingReferences`: ResponseStorageBindingReferences
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.GetStorageBindingReferences`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetStorageBindingReferencesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseStorageBindingReferences**](ResponseStorageBindingReferences.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStorageBindings

> ResponseStorageBindingList ListStorageBindings(ctx).Execute()

查询 Storage 列表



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
	resp, r, err := apiClient.StorageBindingsAPI.ListStorageBindings(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.ListStorageBindings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStorageBindings`: ResponseStorageBindingList
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.ListStorageBindings`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListStorageBindingsRequest struct via the builder pattern


### Return type

[**ResponseStorageBindingList**](ResponseStorageBindingList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStorageObjects

> ResponseStorageObjects ListStorageObjects(ctx, id).Prefix(prefix).Page(page).Execute()

浏览 Storage 中的对象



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
	prefix := "prefix_example" // string |  (optional)
	page := "page_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StorageBindingsAPI.ListStorageObjects(context.Background(), id).Prefix(prefix).Page(page).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.ListStorageObjects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStorageObjects`: ResponseStorageObjects
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.ListStorageObjects`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListStorageObjectsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **prefix** | **string** |  | 
 **page** | **string** |  | 

### Return type

[**ResponseStorageObjects**](ResponseStorageObjects.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateStorageBindingCredentials

> ResponseStorageBinding UpdateStorageBindingCredentials(ctx, id).RequestStorageBindingCredentials(requestStorageBindingCredentials).IdempotencyKey(idempotencyKey).Execute()

更新 Storage 凭据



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
	requestStorageBindingCredentials := *openapiclient.NewRequestStorageBindingCredentials("AccessKey_example", "SecretKey_example") // RequestStorageBindingCredentials | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.StorageBindingsAPI.UpdateStorageBindingCredentials(context.Background(), id).RequestStorageBindingCredentials(requestStorageBindingCredentials).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `StorageBindingsAPI.UpdateStorageBindingCredentials``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateStorageBindingCredentials`: ResponseStorageBinding
	fmt.Fprintf(os.Stdout, "Response from `StorageBindingsAPI.UpdateStorageBindingCredentials`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateStorageBindingCredentialsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requestStorageBindingCredentials** | [**RequestStorageBindingCredentials**](RequestStorageBindingCredentials.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseStorageBinding**](ResponseStorageBinding.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

