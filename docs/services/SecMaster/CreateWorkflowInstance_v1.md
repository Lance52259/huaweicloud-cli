# CreateWorkflowInstance

创建流程实例

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/{{workflow_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    流程ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --action_type
    required    string    body    **参数解释**:
    action的类型
    - workflow 流程
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - workflow
    
    **默认值**: 
    不涉及
  --command_type
    required    string    body    **参数解释**:
    操作流程实例的指令
    - ActionInstanceRunCommand 运行流程实例
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - ActionInstanceRunCommand
    
    **默认值**: 
    不涉及
  --action_id
    optional    string    body    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及
  --action_instance_id
    optional    string    body    **参数解释**:
    流程实例的ID
    **约束限制**:
    不涉及
  --playbook_context.data_object.content.{*}
    optional    object    body    流程实例上下文内容
  --playbook_context.data_object.dataclass.id
    optional    string    body    **参数解释**:
    数据类的ID
    **取值范围**:
    不涉及
  --playbook_context.data_object.dataclass.name
    optional    string    body    **参数解释**:
    数据类的名称
    **取值范围**:
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster CreateWorkflowInstance/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_id": "value",
    "action_instance_id": "value",
    "action_type": "value",
    "command_type": "value",
    "playbook_context": {
      "data_object": {
        "content": {
          "{*}": "value"
        },
        "dataclass": {
          "id": "value",
          "name": "value"
        }
      }
    }
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  command_type
    string    **参数解释**:
    操作流程实例的指令
    - ActionInstanceRunCommand 运行流程实例
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - ActionInstanceRunCommand
    
    **默认值**: 
    不涉及
  action_type
    string    **参数解释**:
    action的类型
    - workflow 流程
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - workflow
    
    **默认值**: 
    不涉及
  action_id
    string    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及
  action_instance_id
    string    **参数解释**:
    流程实例的ID
    **约束限制**:
    不涉及
  playbook_context.data_object.content.{*}
    object    流程实例上下文内容
  playbook_context.data_object.dataclass.id
    string    **参数解释**:
    数据类的ID
    **取值范围**:
    不涉及
  playbook_context.data_object.dataclass.name
    string    **参数解释**:
    数据类的名称
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_id": "446255ce-XXXXXXXXXX-0b4931",
  "action_instance_id": "1111xxxxxxxxxxxxxx111",
  "action_type": "workflow",
  "command_type": "ActionInstanceRunCommand",
  "playbook_context": {
    "data_object": {
      "content": {
        "key": {},
        "name": {}
      },
      "dataclass": {
        "name": "Alert"
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
