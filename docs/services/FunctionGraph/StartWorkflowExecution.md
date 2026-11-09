# StartWorkflowExecution

以异步执行方式启动函数流

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Create-Time
    optional    string    header    workflowRun task create time
  --X-WorkflowRun-ID
    optional    string    header    workflowRun id
  --X-WorkflowRun-MergeFnParameters
    optional    string    header    Combines the output of the previous node with the input of the next node into an input.
  --workflow_id
    required    string    path    函数流定义ID
  --input
    required    object    body    定义函数执行时的入参，支持使用JSONPATH进行映射，以及指定默认值
  --headers
    optional    object    body    函数执行时需要的Header
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph StartWorkflowExecution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph StartWorkflowExecution --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "headers": {
      "tenantId": "user1"
    },
    "input": {
      "arg1": "argument_1",
      "arg2": "argument_2"
    }
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph StartWorkflowExecution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_id
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
