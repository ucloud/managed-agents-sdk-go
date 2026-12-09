# ResponseSessionListDataInnerAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Version** | **int64** |  | 
**Type** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **NullableString** |  | [optional] 
**System** | Pointer to **NullableString** |  | [optional] 
**Model** | Pointer to [**ResponseSessionListDataInnerAgentModel**](ResponseSessionListDataInnerAgentModel.md) |  | [optional] 
**Tools** | Pointer to **[]interface{}** |  | [optional] 
**McpServers** | Pointer to **[]interface{}** |  | [optional] 
**Skills** | Pointer to [**[]ResponseSessionListDataInnerAgentSkillsInner**](ResponseSessionListDataInnerAgentSkillsInner.md) |  | [optional] 
**WorkspaceAgentsMd** | Pointer to **bool** |  | [optional] 
**ContextManagement** | Pointer to **[]interface{}** |  | [optional] 

## Methods

### NewResponseSessionListDataInnerAgent

`func NewResponseSessionListDataInnerAgent(id string, version int64, ) *ResponseSessionListDataInnerAgent`

NewResponseSessionListDataInnerAgent instantiates a new ResponseSessionListDataInnerAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionListDataInnerAgentWithDefaults

`func NewResponseSessionListDataInnerAgentWithDefaults() *ResponseSessionListDataInnerAgent`

NewResponseSessionListDataInnerAgentWithDefaults instantiates a new ResponseSessionListDataInnerAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseSessionListDataInnerAgent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseSessionListDataInnerAgent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseSessionListDataInnerAgent) SetId(v string)`

SetId sets Id field to given value.


### GetVersion

`func (o *ResponseSessionListDataInnerAgent) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseSessionListDataInnerAgent) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseSessionListDataInnerAgent) SetVersion(v int64)`

SetVersion sets Version field to given value.


### GetType

`func (o *ResponseSessionListDataInnerAgent) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSessionListDataInnerAgent) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSessionListDataInnerAgent) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ResponseSessionListDataInnerAgent) HasType() bool`

HasType returns a boolean if a field has been set.

### GetName

`func (o *ResponseSessionListDataInnerAgent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseSessionListDataInnerAgent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseSessionListDataInnerAgent) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ResponseSessionListDataInnerAgent) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *ResponseSessionListDataInnerAgent) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseSessionListDataInnerAgent) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseSessionListDataInnerAgent) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ResponseSessionListDataInnerAgent) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *ResponseSessionListDataInnerAgent) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ResponseSessionListDataInnerAgent) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetSystem

`func (o *ResponseSessionListDataInnerAgent) GetSystem() string`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *ResponseSessionListDataInnerAgent) GetSystemOk() (*string, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *ResponseSessionListDataInnerAgent) SetSystem(v string)`

SetSystem sets System field to given value.

### HasSystem

`func (o *ResponseSessionListDataInnerAgent) HasSystem() bool`

HasSystem returns a boolean if a field has been set.

### SetSystemNil

`func (o *ResponseSessionListDataInnerAgent) SetSystemNil(b bool)`

 SetSystemNil sets the value for System to be an explicit nil

### UnsetSystem
`func (o *ResponseSessionListDataInnerAgent) UnsetSystem()`

UnsetSystem ensures that no value is present for System, not even an explicit nil
### GetModel

`func (o *ResponseSessionListDataInnerAgent) GetModel() ResponseSessionListDataInnerAgentModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ResponseSessionListDataInnerAgent) GetModelOk() (*ResponseSessionListDataInnerAgentModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ResponseSessionListDataInnerAgent) SetModel(v ResponseSessionListDataInnerAgentModel)`

SetModel sets Model field to given value.

### HasModel

`func (o *ResponseSessionListDataInnerAgent) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetTools

`func (o *ResponseSessionListDataInnerAgent) GetTools() []interface{}`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ResponseSessionListDataInnerAgent) GetToolsOk() (*[]interface{}, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ResponseSessionListDataInnerAgent) SetTools(v []interface{})`

SetTools sets Tools field to given value.

### HasTools

`func (o *ResponseSessionListDataInnerAgent) HasTools() bool`

HasTools returns a boolean if a field has been set.

### GetMcpServers

`func (o *ResponseSessionListDataInnerAgent) GetMcpServers() []interface{}`

GetMcpServers returns the McpServers field if non-nil, zero value otherwise.

### GetMcpServersOk

`func (o *ResponseSessionListDataInnerAgent) GetMcpServersOk() (*[]interface{}, bool)`

GetMcpServersOk returns a tuple with the McpServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServers

`func (o *ResponseSessionListDataInnerAgent) SetMcpServers(v []interface{})`

SetMcpServers sets McpServers field to given value.

### HasMcpServers

`func (o *ResponseSessionListDataInnerAgent) HasMcpServers() bool`

HasMcpServers returns a boolean if a field has been set.

### GetSkills

`func (o *ResponseSessionListDataInnerAgent) GetSkills() []ResponseSessionListDataInnerAgentSkillsInner`

GetSkills returns the Skills field if non-nil, zero value otherwise.

### GetSkillsOk

`func (o *ResponseSessionListDataInnerAgent) GetSkillsOk() (*[]ResponseSessionListDataInnerAgentSkillsInner, bool)`

GetSkillsOk returns a tuple with the Skills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkills

`func (o *ResponseSessionListDataInnerAgent) SetSkills(v []ResponseSessionListDataInnerAgentSkillsInner)`

SetSkills sets Skills field to given value.

### HasSkills

`func (o *ResponseSessionListDataInnerAgent) HasSkills() bool`

HasSkills returns a boolean if a field has been set.

### GetWorkspaceAgentsMd

`func (o *ResponseSessionListDataInnerAgent) GetWorkspaceAgentsMd() bool`

GetWorkspaceAgentsMd returns the WorkspaceAgentsMd field if non-nil, zero value otherwise.

### GetWorkspaceAgentsMdOk

`func (o *ResponseSessionListDataInnerAgent) GetWorkspaceAgentsMdOk() (*bool, bool)`

GetWorkspaceAgentsMdOk returns a tuple with the WorkspaceAgentsMd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceAgentsMd

`func (o *ResponseSessionListDataInnerAgent) SetWorkspaceAgentsMd(v bool)`

SetWorkspaceAgentsMd sets WorkspaceAgentsMd field to given value.

### HasWorkspaceAgentsMd

`func (o *ResponseSessionListDataInnerAgent) HasWorkspaceAgentsMd() bool`

HasWorkspaceAgentsMd returns a boolean if a field has been set.

### GetContextManagement

`func (o *ResponseSessionListDataInnerAgent) GetContextManagement() []interface{}`

GetContextManagement returns the ContextManagement field if non-nil, zero value otherwise.

### GetContextManagementOk

`func (o *ResponseSessionListDataInnerAgent) GetContextManagementOk() (*[]interface{}, bool)`

GetContextManagementOk returns a tuple with the ContextManagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextManagement

`func (o *ResponseSessionListDataInnerAgent) SetContextManagement(v []interface{})`

SetContextManagement sets ContextManagement field to given value.

### HasContextManagement

`func (o *ResponseSessionListDataInnerAgent) HasContextManagement() bool`

HasContextManagement returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


