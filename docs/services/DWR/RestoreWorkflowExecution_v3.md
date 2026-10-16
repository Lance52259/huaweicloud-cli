# RestoreWorkflowExecution

本接口用于恢复一个执行失败状态的工作流实例。恢复后，工作流实例将从上次失败的状态处继续执行，而工作流步骤中已经执行成功的状态不会再执行。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/workflows/{{graph_name}}/workflowexecution/{{execution_name}}/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_name
    required    string    path    工作流实例名。
  --graph_name
    required    string    path    工作流名。
```

## 请求示例

```bash
hcloud DWR RestoreWorkflowExecution/v3 --cli-profile=profileName --project_id=value --execution_name=value --graph_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_urn
    string    运行实例的URN。
  restored_at
    string    运行实例的恢复启动时间。
  execution_name
    string    运行实例的名字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK\nDate:  Thu, 27 Aug 2020 12:38:10 GMT\nContent-Length: 100\nX-Request-ID: 000001742FE8FB3CCA20173B00807C43\n\n{\n    \"execution_urn\": \"urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:execution:\u003cgraph_name\u003e:\u003cexecution_name\u003e:\u003cdomain_id\u003e\", // 运行实例的URN。\n    \"execution_name\": \"\u003cexecution_name\u003e\", // 运行实例的恢复启动时间。\n    \"restored_at\": \"2020-04-23T13:37:43.847Z\" // 运行实例的名字。\n}"
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
