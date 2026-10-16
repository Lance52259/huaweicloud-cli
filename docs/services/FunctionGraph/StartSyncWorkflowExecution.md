# StartSyncWorkflowExecution

以同步执行方式启动函数流（仅快速模式函数流支持）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/sync-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    函数流定义ID
  --input
    required    object    body    定义函数执行时的入参，支持使用JSONPATH进行映射，以及指定默认值
  --headers
    optional    object    body    函数执行时需要的Header
```

## 请求示例

1. 执行 `hcloud FunctionGraph StartSyncWorkflowExecution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph StartSyncWorkflowExecution --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "headers": "value",
    "input": "value"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud FunctionGraph StartSyncWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_id
    string    流程实例ID
  status
    string    流程执行最终状态
  output
    object    函数流的执行结果，JSON格式，仅在status为success时有值
  errors.[N].node_id
    string    流程节点ID
  errors.[N].error_message
    string    错误详细信息
  errors.[N].begin_time
    string    流程实例创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  errors.[N].end_time
    string    流程实例结束时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  begin_time
    string    流程实例创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  end_time
    string    流程实例结束时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
