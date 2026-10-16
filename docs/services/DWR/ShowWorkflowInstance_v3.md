# ShowWorkflowInstance

本接口用于查询指定工作流实例详细。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflows/{{graph_name}}/workflowexecution/{{execution_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_name
    required    string    path    工作流实例名称。
  --graph_name
    required    string    path    工作流名称。
```

## 请求示例

```bash
hcloud DWR ShowWorkflowInstance/v3 --cli-profile=profileName --project_id=value --execution_name=value --graph_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflow_id
    string    流程定义ID
    
    最小长度：1
    
    最大长度：64
  workflow_urn
    string    函数工作流URN, 格式为： urn:fss:<region_id>:<project_id>:workflow:<package>:<workflow_name>:<version> 注意： package当前只支持default version当前只支持latest
  execution_id
    string    流程执行实例ID
    
    最小长度：1
    
    最大长度：64
  status
    string    流程实例执行状态
    
    最小长度：1
    
    最大长度：32
    
    枚举值：
    
    success
    
    fail
    
    running
    
    timeout
    
    cancel
  headers
    object    函数执行时需要的Header。
  input
    object    函数执行时的入参
  output
    object    函数执行结果
  begin_time
    string    流程实例创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
    
    最小长度：0
    
    最大长度：64
  end_time
    string    流程实例结束时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
    
    最小长度：0
    
    最大长度：64
  last_update_time
    string    流程实例上次更新时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
    
    最小长度：0
    
    最大长度：64
  created_by
    string    流程实例创建者
    
    最小长度：1
    
    最大长度：32
  node_execution_details.[N].status
    string    流程节点执行状态
    
    最小长度：1
    
    最大长度：32
    
    枚举值：
    
    success
    
    fail
    
    running
    
    timeout
    
    cancel
  node_execution_details.[N].input
    object    函数执行时的入参
  node_execution_details.[N].output
    object    函数执行结果
  node_execution_details.[N].begin_time
    integer    节点启动时间，UTC毫秒时间戳格式
    
    最小值：0
    
    最大值：99999999999999999
  node_execution_details.[N].end_time
    integer    节点结束时间，UTC毫秒时间戳格式
    
    最小值：0
    
    最大值：99999999999999999
  node_execution_details.[N].error_message
    string    节点错误信息，仅在节点出错时非空
  node_execution_details.[N].request_id
    string    流程节点请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK\nDate: Thu, 27 Aug 2020 12:38:10 GMT\nContent-Length: 100\nContent-Type: application/json\nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085\n{\n    \"execution_info\": {\n        \"input\": \"[{\\\"x\\\":123,\\\"y\\\":321},{\\\"x\\\":586}]\",\n        \"isTest\": true,\n        \"graph_urn\": \"urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:graph:\u003cgraph_name\u003e\",\n        \"execution_urn\": \"urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:execution:\u003cgraph_name\u003e:\u003cexecution_name\u003e:\u003cdomain_id\u003e\",\n        \"execution_name\": \"\u003cexecution_name\u003e\",\n        \"started_at\": \"2017-11-13T07:14:04.849Z\",\n        \"state_map\": {\n            \"next1\": {\n                \"state_name\": \"next1\",\n                \"status\": \"NOTRUNNING\",\n                \"type\": \"NOOP\"\n            },\n            \"end1\": {\n                \"state_name\": \"end1\",\n                \"status\": \"NOTRUNNING\",\n                \"type\": \"END\"\n            },\n            \"hello\": {\n                \"state_name\": \"hello\",\n                \"status\": \"RUNNING\",\n                \"started_at\": \"2017-11-13T07:14:04.893Z\",\n                \"type\": \"DELAY\",\n                \"input\": \"[{\\\"x\\\":123,\\\"y\\\":321},{\\\"x\\\":586}]\"\n            }\n        },\n        \"start_state\": \"hello\",\n        \"execution_state\": \"RUNNING\",\n        \"execution_type\": \"APICALL\"\n    }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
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
