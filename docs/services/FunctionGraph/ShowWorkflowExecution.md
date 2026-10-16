# ShowWorkflowExecution

获取指定函数流执行实例。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions/{{execution_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Get-Workflow-Full-History-Data
    optional    boolean    header    获取函数流执行详情完整输出值
  --execution_id
    required    string    path    函数流执行实例ID
  --workflow_id
    required    string    path    函数工作流ID
```

## 请求示例

```bash
hcloud FunctionGraph ShowWorkflowExecution --cli-profile=profileName --project_id=value --execution_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflow_id
    string    流程定义ID
  workflow_urn
    string    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  execution_id
    string    流程执行实例ID
  status
    string    流程实例执行状态
  headers
    object    函数执行时需要的Header
  input
    object    函数执行时的入参
  output
    object    函数执行结果
  begin_time
    string    流程实例创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  end_time
    string    流程实例结束时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  last_update_time
    string    流程实例上次更新时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  created_by
    string    流程实例创建者
  node_execution_details.[N].node_id
    string    流程节点ID
  node_execution_details.[N].node_name
    string    流程节点名称
  node_execution_details.[N].execution_id
    string    流程节点执行ID
  node_execution_details.[N].executions.[N].status
    string    流程节点执行状态
  node_execution_details.[N].executions.[N].input
    object    函数执行时的入参
  node_execution_details.[N].executions.[N].output
    object    函数执行结果
  node_execution_details.[N].executions.[N].begin_time
    integer    节点启动时间，UTC毫秒时间戳格式
  node_execution_details.[N].executions.[N].end_time
    integer    节点结束时间，UTC毫秒时间戳格式
  node_execution_details.[N].executions.[N].error_message
    object    节点错误信息，仅在节点出错时非空
  node_execution_details.[N].executions.[N].request_id
    string    流程节点请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
