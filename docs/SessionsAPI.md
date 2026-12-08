# \SessionsAPI

All URIs are relative to *https://console.amanager.cn*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddSessionResource**](SessionsAPI.md#AddSessionResource) | **Post** /v1/sessions/{id}/resources | 挂载文件到 Session
[**CancelSessionTask**](SessionsAPI.md#CancelSessionTask) | **Post** /v1/sessions/{id}/tasks/{task_id}/cancel | 停止后台任务
[**CreateSession**](SessionsAPI.md#CreateSession) | **Post** /v1/sessions | 创建 Session
[**DeleteSession**](SessionsAPI.md#DeleteSession) | **Delete** /v1/sessions/{id} | 删除 Session
[**GetSession**](SessionsAPI.md#GetSession) | **Get** /v1/sessions/{id} | 查询 Session 详情
[**GetSessionTask**](SessionsAPI.md#GetSessionTask) | **Get** /v1/sessions/{id}/tasks/{task_id} | 查询后台任务
[**GetSessionUsage**](SessionsAPI.md#GetSessionUsage) | **Get** /v1/sessions/{id}/usage | 查询 Session 用量
[**GetTurn**](SessionsAPI.md#GetTurn) | **Get** /v1/sessions/{id}/turns/{input_event_id} | 查询会话一轮的结果
[**ListEvents**](SessionsAPI.md#ListEvents) | **Get** /v1/sessions/{id}/events | 查询会话事件
[**ListSessionResources**](SessionsAPI.md#ListSessionResources) | **Get** /v1/sessions/{id}/resources | 查询 Session 挂载资源
[**ListSessionTasks**](SessionsAPI.md#ListSessionTasks) | **Get** /v1/sessions/{id}/tasks | 查询 Session 后台任务
[**ListSessions**](SessionsAPI.md#ListSessions) | **Get** /v1/sessions | 查询 Session 列表
[**SendEvent**](SessionsAPI.md#SendEvent) | **Post** /v1/sessions/{id}/events | 发送会话事件
[**SessionObservability**](SessionsAPI.md#SessionObservability) | **Get** /v1/sessions/{id}/observability | 获取会话观测数据
[**SessionTraceLinks**](SessionsAPI.md#SessionTraceLinks) | **Get** /v1/sessions/{id}/trace_links | 获取会话 Trace 链接
[**StreamEvents**](SessionsAPI.md#StreamEvents) | **Get** /v1/sessions/{id}/events/stream | 流式获取会话事件



## AddSessionResource

> ResponseSessionResource AddSessionResource(ctx, id).RequestResourceInput(requestResourceInput).IdempotencyKey(idempotencyKey).Execute()

挂载文件到 Session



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
	requestResourceInput := *openapiclient.NewRequestResourceInput("Type_example", "FileId_example") // RequestResourceInput | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.AddSessionResource(context.Background(), id).RequestResourceInput(requestResourceInput).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.AddSessionResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddSessionResource`: ResponseSessionResource
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.AddSessionResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddSessionResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requestResourceInput** | [**RequestResourceInput**](RequestResourceInput.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseSessionResource**](ResponseSessionResource.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelSessionTask

> ResponseTask CancelSessionTask(ctx, id, taskId).Execute()

停止后台任务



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
	taskId := "taskId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.CancelSessionTask(context.Background(), id, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.CancelSessionTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelSessionTask`: ResponseTask
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.CancelSessionTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 
**taskId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelSessionTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ResponseTask**](ResponseTask.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSession

> ResponseSession CreateSession(ctx).RequestSessionCreate(requestSessionCreate).IdempotencyKey(idempotencyKey).Execute()

创建 Session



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
	requestSessionCreate := *openapiclient.NewRequestSessionCreate(*openapiclient.NewRequestSessionCreateAgent("Type_example", "Id_example"), "EnvironmentId_example") // RequestSessionCreate | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.CreateSession(context.Background()).RequestSessionCreate(requestSessionCreate).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.CreateSession``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSession`: ResponseSession
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.CreateSession`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSessionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **requestSessionCreate** | [**RequestSessionCreate**](RequestSessionCreate.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseSession**](ResponseSession.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteSession

> ResponseSessionDeleted DeleteSession(ctx, id).IdempotencyKey(idempotencyKey).Execute()

删除 Session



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
	resp, r, err := apiClient.SessionsAPI.DeleteSession(context.Background(), id).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.DeleteSession``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSession`: ResponseSessionDeleted
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.DeleteSession`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSessionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseSessionDeleted**](ResponseSessionDeleted.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSession

> ResponseSession GetSession(ctx, id).Execute()

查询 Session 详情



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
	resp, r, err := apiClient.SessionsAPI.GetSession(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.GetSession``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSession`: ResponseSession
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.GetSession`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSessionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseSession**](ResponseSession.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSessionTask

> ResponseTask GetSessionTask(ctx, id, taskId).Execute()

查询后台任务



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
	taskId := "taskId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.GetSessionTask(context.Background(), id, taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.GetSessionTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSessionTask`: ResponseTask
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.GetSessionTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 
**taskId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSessionTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ResponseTask**](ResponseTask.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSessionUsage

> ResponseSessionUsage GetSessionUsage(ctx, id).Execute()

查询 Session 用量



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
	resp, r, err := apiClient.SessionsAPI.GetSessionUsage(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.GetSessionUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSessionUsage`: ResponseSessionUsage
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.GetSessionUsage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSessionUsageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseSessionUsage**](ResponseSessionUsage.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTurn

> ResponseTurn GetTurn(ctx, id, inputEventId).WaitMs(waitMs).Execute()

查询会话一轮的结果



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
	inputEventId := "inputEventId_example" // string | 
	waitMs := int64(56) // int64 |  (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.GetTurn(context.Background(), id, inputEventId).WaitMs(waitMs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.GetTurn``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTurn`: ResponseTurn
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.GetTurn`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 
**inputEventId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTurnRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **waitMs** | **int64** |  | [default to 0]

### Return type

[**ResponseTurn**](ResponseTurn.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListEvents

> ResponseEventList ListEvents(ctx, id).Limit(limit).Page(page).Order(order).Types(types).Execute()

查询会话事件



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
	order := "order_example" // string |  (optional) (default to "asc")
	types := []string{"Types_example"} // []string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.ListEvents(context.Background(), id).Limit(limit).Page(page).Order(order).Types(types).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.ListEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEvents`: ResponseEventList
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.ListEvents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 
 **order** | **string** |  | [default to &quot;asc&quot;]
 **types** | **[]string** |  | 

### Return type

[**ResponseEventList**](ResponseEventList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSessionResources

> ResponseSessionResourceList ListSessionResources(ctx, id).Limit(limit).Page(page).Execute()

查询 Session 挂载资源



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
	resp, r, err := apiClient.SessionsAPI.ListSessionResources(context.Background(), id).Limit(limit).Page(page).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.ListSessionResources``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSessionResources`: ResponseSessionResourceList
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.ListSessionResources`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListSessionResourcesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 

### Return type

[**ResponseSessionResourceList**](ResponseSessionResourceList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSessionTasks

> ResponseTaskList ListSessionTasks(ctx, id).Limit(limit).Page(page).State(state).Execute()

查询 Session 后台任务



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
	state := "state_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.ListSessionTasks(context.Background(), id).Limit(limit).Page(page).State(state).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.ListSessionTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSessionTasks`: ResponseTaskList
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.ListSessionTasks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiListSessionTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 
 **state** | **string** |  | 

### Return type

[**ResponseTaskList**](ResponseTaskList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSessions

> ResponseSessionList ListSessions(ctx).Limit(limit).Page(page).Offset(offset).AgentId(agentId).Archived(archived).EnvironmentId(environmentId).Q(q).Order(order).Status(status).Execute()

查询 Session 列表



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
	offset := int64(56) // int64 |  (optional)
	agentId := "agentId_example" // string |  (optional)
	archived := "archived_example" // string |  (optional) (default to "false")
	environmentId := "environmentId_example" // string |  (optional)
	q := "q_example" // string |  (optional)
	order := "order_example" // string |  (optional) (default to "desc")
	status := []string{"Status_example"} // []string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.ListSessions(context.Background()).Limit(limit).Page(page).Offset(offset).AgentId(agentId).Archived(archived).EnvironmentId(environmentId).Q(q).Order(order).Status(status).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.ListSessions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSessions`: ResponseSessionList
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.ListSessions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSessionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int64** |  | [default to 20]
 **page** | **string** |  | 
 **offset** | **int64** |  | 
 **agentId** | **string** |  | 
 **archived** | **string** |  | [default to &quot;false&quot;]
 **environmentId** | **string** |  | 
 **q** | **string** |  | 
 **order** | **string** |  | [default to &quot;desc&quot;]
 **status** | **[]string** |  | 

### Return type

[**ResponseSessionList**](ResponseSessionList.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendEvent

> ResponseEventSend SendEvent(ctx, id).RequestEventSubmit(requestEventSubmit).IdempotencyKey(idempotencyKey).Execute()

发送会话事件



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
	requestEventSubmit := *openapiclient.NewRequestEventSubmit([]openapiclient.EventInput{openapiclient.EventInput{InputUserArchive: openapiclient.NewInputUserArchive("Type_example")}}) // RequestEventSubmit | 
	idempotencyKey := "idempotencyKey_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.SendEvent(context.Background(), id).RequestEventSubmit(requestEventSubmit).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.SendEvent``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendEvent`: ResponseEventSend
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.SendEvent`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendEventRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requestEventSubmit** | [**RequestEventSubmit**](RequestEventSubmit.md) |  | 
 **idempotencyKey** | **string** |  | 

### Return type

[**ResponseEventSend**](ResponseEventSend.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SessionObservability

> ResponseSessionObservability SessionObservability(ctx, id).Execute()

获取会话观测数据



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
	resp, r, err := apiClient.SessionsAPI.SessionObservability(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.SessionObservability``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SessionObservability`: ResponseSessionObservability
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.SessionObservability`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiSessionObservabilityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseSessionObservability**](ResponseSessionObservability.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SessionTraceLinks

> ResponseTraceLinks SessionTraceLinks(ctx, id).Execute()

获取会话 Trace 链接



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
	resp, r, err := apiClient.SessionsAPI.SessionTraceLinks(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.SessionTraceLinks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SessionTraceLinks`: ResponseTraceLinks
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.SessionTraceLinks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiSessionTraceLinksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResponseTraceLinks**](ResponseTraceLinks.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StreamEvents

> EventStream StreamEvents(ctx, id).EventDeltas(eventDeltas).Execute()

流式获取会话事件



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
	eventDeltas := "eventDeltas_example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SessionsAPI.StreamEvents(context.Background(), id).EventDeltas(eventDeltas).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SessionsAPI.StreamEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StreamEvents`: EventStream
	fmt.Fprintf(os.Stdout, "Response from `SessionsAPI.StreamEvents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiStreamEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **eventDeltas** | **string** |  | 

### Return type

[**EventStream**](EventStream.md)

### Authorization

[ApiKey](../README.md#ApiKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/event-stream, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

