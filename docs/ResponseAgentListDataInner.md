# ResponseAgentListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Version** | **int64** |  | 
**Name** | **string** |  | 
**Description** | **NullableString** |  | 
**System** | **NullableString** |  | 
**Model** | [**ResponseAgentListDataInnerModel**](ResponseAgentListDataInnerModel.md) |  | 
**Tools** | **[]interface{}** |  | 
**McpServers** | **[]interface{}** |  | 
**Skills** | [**[]ResponseAgentListDataInnerSkillsInner**](ResponseAgentListDataInnerSkillsInner.md) |  | 
**WorkspaceAgentsMd** | **bool** |  | 
**ContextManagement** | **[]interface{}** |  | 
**CreatedBy** | **string** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 
**ArchivedAt** | **NullableString** |  | 

## Methods

### NewResponseAgentListDataInner

`func NewResponseAgentListDataInner(id string, type_ string, version int64, name string, description NullableString, system NullableString, model ResponseAgentListDataInnerModel, tools []interface{}, mcpServers []interface{}, skills []ResponseAgentListDataInnerSkillsInner, workspaceAgentsMd bool, contextManagement []interface{}, createdBy string, createdAt string, updatedAt string, archivedAt NullableString, ) *ResponseAgentListDataInner`

NewResponseAgentListDataInner instantiates a new ResponseAgentListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseAgentListDataInnerWithDefaults

`func NewResponseAgentListDataInnerWithDefaults() *ResponseAgentListDataInner`

NewResponseAgentListDataInnerWithDefaults instantiates a new ResponseAgentListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseAgentListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseAgentListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseAgentListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseAgentListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseAgentListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseAgentListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetVersion

`func (o *ResponseAgentListDataInner) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseAgentListDataInner) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseAgentListDataInner) SetVersion(v int64)`

SetVersion sets Version field to given value.


### GetName

`func (o *ResponseAgentListDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseAgentListDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseAgentListDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ResponseAgentListDataInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseAgentListDataInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseAgentListDataInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *ResponseAgentListDataInner) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ResponseAgentListDataInner) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetSystem

`func (o *ResponseAgentListDataInner) GetSystem() string`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *ResponseAgentListDataInner) GetSystemOk() (*string, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *ResponseAgentListDataInner) SetSystem(v string)`

SetSystem sets System field to given value.


### SetSystemNil

`func (o *ResponseAgentListDataInner) SetSystemNil(b bool)`

 SetSystemNil sets the value for System to be an explicit nil

### UnsetSystem
`func (o *ResponseAgentListDataInner) UnsetSystem()`

UnsetSystem ensures that no value is present for System, not even an explicit nil
### GetModel

`func (o *ResponseAgentListDataInner) GetModel() ResponseAgentListDataInnerModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ResponseAgentListDataInner) GetModelOk() (*ResponseAgentListDataInnerModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ResponseAgentListDataInner) SetModel(v ResponseAgentListDataInnerModel)`

SetModel sets Model field to given value.


### GetTools

`func (o *ResponseAgentListDataInner) GetTools() []interface{}`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ResponseAgentListDataInner) GetToolsOk() (*[]interface{}, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ResponseAgentListDataInner) SetTools(v []interface{})`

SetTools sets Tools field to given value.


### GetMcpServers

`func (o *ResponseAgentListDataInner) GetMcpServers() []interface{}`

GetMcpServers returns the McpServers field if non-nil, zero value otherwise.

### GetMcpServersOk

`func (o *ResponseAgentListDataInner) GetMcpServersOk() (*[]interface{}, bool)`

GetMcpServersOk returns a tuple with the McpServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServers

`func (o *ResponseAgentListDataInner) SetMcpServers(v []interface{})`

SetMcpServers sets McpServers field to given value.


### GetSkills

`func (o *ResponseAgentListDataInner) GetSkills() []ResponseAgentListDataInnerSkillsInner`

GetSkills returns the Skills field if non-nil, zero value otherwise.

### GetSkillsOk

`func (o *ResponseAgentListDataInner) GetSkillsOk() (*[]ResponseAgentListDataInnerSkillsInner, bool)`

GetSkillsOk returns a tuple with the Skills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkills

`func (o *ResponseAgentListDataInner) SetSkills(v []ResponseAgentListDataInnerSkillsInner)`

SetSkills sets Skills field to given value.


### GetWorkspaceAgentsMd

`func (o *ResponseAgentListDataInner) GetWorkspaceAgentsMd() bool`

GetWorkspaceAgentsMd returns the WorkspaceAgentsMd field if non-nil, zero value otherwise.

### GetWorkspaceAgentsMdOk

`func (o *ResponseAgentListDataInner) GetWorkspaceAgentsMdOk() (*bool, bool)`

GetWorkspaceAgentsMdOk returns a tuple with the WorkspaceAgentsMd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceAgentsMd

`func (o *ResponseAgentListDataInner) SetWorkspaceAgentsMd(v bool)`

SetWorkspaceAgentsMd sets WorkspaceAgentsMd field to given value.


### GetContextManagement

`func (o *ResponseAgentListDataInner) GetContextManagement() []interface{}`

GetContextManagement returns the ContextManagement field if non-nil, zero value otherwise.

### GetContextManagementOk

`func (o *ResponseAgentListDataInner) GetContextManagementOk() (*[]interface{}, bool)`

GetContextManagementOk returns a tuple with the ContextManagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextManagement

`func (o *ResponseAgentListDataInner) SetContextManagement(v []interface{})`

SetContextManagement sets ContextManagement field to given value.


### GetCreatedBy

`func (o *ResponseAgentListDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseAgentListDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseAgentListDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseAgentListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseAgentListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseAgentListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseAgentListDataInner) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseAgentListDataInner) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseAgentListDataInner) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetArchivedAt

`func (o *ResponseAgentListDataInner) GetArchivedAt() string`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ResponseAgentListDataInner) GetArchivedAtOk() (*string, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ResponseAgentListDataInner) SetArchivedAt(v string)`

SetArchivedAt sets ArchivedAt field to given value.


### SetArchivedAtNil

`func (o *ResponseAgentListDataInner) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *ResponseAgentListDataInner) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


