# UpdateAopWorkflowVersion

更新流程版本信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    **参数解释**:
    流程版本ID
    **取值范围**:
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --aop_type
    optional    string    body    **参数解释**:
    流程的类型
    - NORMAL 通用
    - SURVEY 调查
    - HEMOSTASIS 止血
    - EASE 缓解
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
    
    **默认值**: 
    不涉及
  --description
    optional    string    body    **参数解释**:
    流程的描述
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --input
    optional    string    body    **参数解释**:
    流程的输入
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --name
    optional    string    body    **参数解释**:
    流程名称
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --output
    optional    string    body    **参数解释**:
    流程的输出
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --status
    optional    string    body    **参数解释**:
    更新流程的动作
    - pending_submit 更新流程基础信息
    - pending_approval 提交审核
    - not_activated 取消激活
    - activated 激活流程
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - pending_submit
    - pending_approval
    - not_activated
    - activated
    
    **默认值**: 
    pending_submit
  --taskconfig
    optional    string    body    **参数解释**:
    流程拓扑图的参数配置
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --taskflow
    optional    string    body    **参数解释**:
    流程的拓扑图的BASE64编码
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --taskflow_type
    optional    string    body    **参数解释**:
    流程的类型
    **约束限制**:
    不涉及        
    **取值范围**:
    - JSON
    
    **默认值**: 
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateAopWorkflowVersion/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateAopWorkflowVersion/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aop_type": "value",
    "description": "value",
    "input": "value",
    "name": "value",
    "output": "value",
    "status": "value",
    "taskconfig": "value",
    "taskflow": "value",
    "taskflow_type": "value"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateAopWorkflowVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true  成功
    - false 失败
  request_id
    string    **参数解释**:
    请求的ID
    **约束限制**:
    不涉及
  data.id
    string    **参数解释**:
    流程版本ID
    **约束限制**:
    不涉及
  data.version_id
    string    **参数解释**:
    流程版本ID
    **约束限制**:
    不涉及
  data.name
    string    **参数解释**:
    流程版本名字
    **约束限制**:
    不涉及
  data.aopworkflow_id
    string    **参数解释**:
    流程ID
    **约束限制**:
    不涉及
  data.description
    string    **参数解释**:
    流程版本的描述
    **取值范围**:
    不涉及
  data.project_id
    string    **参数解释**:
    租户的项目ID
    **约束限制**:
    不涉及
  data.owner_id
    string    **参数解释**:
    所有者ID
    **约束限制**:
    不涉及
  data.creator_id
    string    **参数解释**:
    创建者ID
    **取值范围**:
    不涉及
  data.creator_name
    string    **参数解释**:
    创建者的名称
    **取值范围**:
    不涉及
  data.create_time
    string    **参数解释**:
    创建时间
    **取值范围**:
    不涉及
  data.modifier_id
    string    **参数解释**:
    更新者的ID
    **取值范围**:
    不涉及
  data.modifier_name
    string    **参数解释**:
    更新者的名称
    **取值范围**:
    不涉及
  data.update_time
    string    **参数解释**:
    更新的时间
    **取值范围**:
    不涉及
  data.enabled
    boolean    **参数解释**:
    是否已启用
    **约束限制**:
    不涉及        
    **取值范围**:
    - true  已启用
    - false 未启用
    
    **默认值**: 
    false
  data.status
    string    **参数解释**:
    流程的状态
    - pending_submit 草稿
    - pending_approval 待审核
    - publishing 发布中
    - publish_failed 发布失败
    - not_activated 未激活
    - activated 已激活
    - rejected 审核拒绝
    
    **取值范围**:
    - pending_submit
    - pending_approval
    - publishing
    - publish_failed
    - not_activated
    - activated
    - rejected
  data.version
    string    **参数解释**:
    当前流程的版本
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskconfig
    string    **参数解释**:
    流程拓扑图的参数配置
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskflow
    string    **参数解释**:
    流程的拓扑图的BASE64编码
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskflow_type
    string    **参数解释**:
    流程的类型
    **约束限制**:
    不涉及        
    **取值范围**:
    - JSON
    
    **默认值**: 
    不涉及
  data.aop_type
    string    **参数解释**:
    流程的类型
    - NORMAL 通用
    - SURVEY 调查
    - HEMOSTASIS 止血
    - EASE 缓解
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
    
    **默认值**: 
    不涉及
  data.input
    string    **参数解释**:
    流程的输入
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.output
    string    **参数解释**:
    流程的输出
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.dataclass_id
    string    **参数解释**:
    数据类的ID
    **取值范围**:
    不涉及
  data.dataclass_name
    string    **参数解释**:
    数据类的名称
    **取值范围**:
    不涉及
  data.workspace_id
    string    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "aop_type": "NORMAL",
    "aopworkflow_id": "c19470f3-5eaf-4572-82e8-2ff094495919",
    "create_time": "2025-07-18T14:55:47.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "",
    "description": "Aop workflow description Test001",
    "id": "f0739f7d-bbc4-46ca-ba79-c29158e0ab8c",
    "input": "",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "Test_aop",
    "output": "",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "status": "pending_submit",
    "taskconfig": "{\"trigger\":{\"advanced\":{\"retry_times\":0,\"retry_interval\":\"30\",\"log_level\":\"Info\"}},\"node_info\":{},\"usertask_info\":{}}",
    "taskflow": "eyJlbGVtZW50VHlwZSI6Int9Iiwid29ya2Zsb3ciOnsiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmRlZmluaXRpb25zIiwiYXR0cmlidXRlcyI6eyJ4bWxuczp4c2kiOiJodHRwOi8vd3d3LnczLm9yZy8yMDAxL1hNTFNjaGVtYS1pbnN0YW5jZSIsInhtbG5zOmJwbW4yIjoiaHR0cDovL3d3dy5vbWcub3JnL3NwZWMvQlBNTi8yMDEwMDUyNC9NT0RFTCIsInhtbG5zOmJwbW5kaSI6Imh0dHA6Ly93d3cub21nLm9yZy9zcGVjL0JQTU4vMjAxMDA1MjQvREkiLCJ4bWxuczpkYyI6Imh0dHA6Ly93d3cub21nLm9yZy9zcGVjL0RELzIwMTAwNTI0L0RDIiwieG1sbnM6ZGkiOiJodHRwOi8vd3d3Lm9tZy5vcmcvc3BlYy9ERC8yMDEwMDUyNC9ESSIsInhtbG5zOnNvYXIiOiJodHRwczovL3NvYy5jbG91ZHNyZS5jb20vc29hci92MiIsImlkIjoiZGlhZ3JhbV9Qcm9jZXNzXzE3NTI4MjEwODY3OTgiLCJ0YXJnZXROYW1lc3BhY2UiOiJodHRwOi8vZmxvd2FibGUub3JnL2JwbW4iLCJ4c2k6c2NoZW1hTG9jYXRpb24iOiJodHRwOi8vd3d3Lm9tZy5vcmcvc3BlYy9CUE1OLzIwMTAwNTI0L01PREVMIEJQTU4yMC54c2QifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOnByb2Nlc3MiLCJhdHRyaWJ1dGVzIjp7ImlkIjoiUHJvY2Vzc18xNzUyODIxMDg2Nzk4IiwibmFtZSI6IlNlcnZpY2VfUHJvY2VzczE3NTI4MjEwODY3OTgiLCJpc0V4ZWN1dGFibGUiOiJ0cnVlIn0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJicG1uMjpzdGFydEV2ZW50IiwiYXR0cmlidXRlcyI6eyJpZCI6IkV2ZW50XzA2anZhbjUifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOm91dGdvaW5nIiwiZWxlbWVudHMiOlt7InR5cGUiOiJ0ZXh0IiwidGV4dCI6IkZsb3dfMTRrbm1nbiJ9XX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmVuZEV2ZW50IiwiYXR0cmlidXRlcyI6eyJpZCI6IkV2ZW50XzFvZGE3dGcifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmluY29taW5nIiwiZWxlbWVudHMiOlt7InR5cGUiOiJ0ZXh0IiwidGV4dCI6IkZsb3dfMTRrbm1nbiJ9XX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOnNlcXVlbmNlRmxvdyIsImF0dHJpYnV0ZXMiOnsiaWQiOiJGbG93XzE0a25tZ24iLCJzb3VyY2VSZWYiOiJFdmVudF8wNmp2YW41IiwidGFyZ2V0UmVmIjoiRXZlbnRfMW9kYTd0ZyJ9fV19LHsidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5EaWFncmFtIiwiYXR0cmlidXRlcyI6eyJpZCI6IkJQTU5EaWFncmFtXzEifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW5kaTpCUE1OUGxhbmUiLCJhdHRyaWJ1dGVzIjp7ImlkIjoiQlBNTlBsYW5lXzEiLCJicG1uRWxlbWVudCI6IlByb2Nlc3NfMTc1MjgyMTA4Njc5OCJ9LCJlbGVtZW50cyI6W3sidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5TaGFwZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJFdmVudF8wNmp2YW41X2RpIiwiYnBtbkVsZW1lbnQiOiJFdmVudF8wNmp2YW41In0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJkYzpCb3VuZHMiLCJhdHRyaWJ1dGVzIjp7IngiOiItMzM4IiwieSI6Ii05OCIsIndpZHRoIjoiMzYiLCJoZWlnaHQiOiIzNiJ9fV19LHsidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5TaGFwZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJFdmVudF8xb2RhN3RnX2RpIiwiYnBtbkVsZW1lbnQiOiJFdmVudF8xb2RhN3RnIn0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJkYzpCb3VuZHMiLCJhdHRyaWJ1dGVzIjp7IngiOiI0MiIsInkiOiItOTgiLCJ3aWR0aCI6IjM2IiwiaGVpZ2h0IjoiMzYifX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW5kaTpCUE1ORWRnZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJGbG93XzE0a25tZ25fZGkiLCJicG1uRWxlbWVudCI6IkZsb3dfMTRrbm1nbiJ9LCJlbGVtZW50cyI6W3sidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiZGk6d2F5cG9pbnQiLCJhdHRyaWJ1dGVzIjp7IngiOiItMzAyIiwieSI6Ii04MCJ9fSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImRpOndheXBvaW50IiwiYXR0cmlidXRlcyI6eyJ4IjoiNDIiLCJ5IjoiLTgwIn19XX1dfV19XX1dfX0=",
    "taskflow_type": "JSON",
    "update_time": "2025-07-18T14:59:28.704Z+0800",
    "version": "",
    "version_id": "f0739f7d-bbc4-46ca-ba79-c29158e0ab8c",
    "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4"
  },
  "message": "",
  "request_id": "",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
