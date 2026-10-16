# ShowWorkflowInfo

本接口用于根据工作流名称查询工作流详细信息。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflows/{{graph_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_name
    required    string    path    工作流名。名称必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符。
```

## 请求示例

```bash
hcloud DWR ShowWorkflowInfo/v3 --cli-profile=profileName --project_id=value --graph_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    工作流的名称。
  created_at
    string    工作流的创建时间。
  definition
    object    工作流的定义。
  graph_urn
    string    工作流的URN。
  description
    string    工作流的描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-04-23T12:20:07.602Z",
  "definition": {
    "agency": "agency",
    "event_defs": {
      "event1": {
        "event_source": "OBS",
        "trigger_bucket": "trigger-bucket-cnnorth5",
        "trigger_prefix": "",
        "trigger_suffix": ".mp5",
        "trigger_type": [
          "ObjectCreated:*"
        ]
      }
    },
    "express_config": {
      "log_level": "NONE",
      "support_anonymous": true
    },
    "inputs": {
      "\u003cparamter name\u003e": {
        "constraints": {
          "valid_values": [
            "TCP",
            "UDP"
          ]
        },
        "default": "TCP",
        "description": "description param1",
        "invisible": true,
        "label": "label_name",
        "template_parameter_name": "\u003ctemplate input param name\u003e",
        "type": "string",
        "value": "TCP"
      }
    },
    "mode": "NORMAL",
    "states": {
      "end": {
        "type": "END"
      },
      "state1": {
        "next_state": "end",
        "payload_filter_in": "$",
        "payload_filter_out": "$",
        "start": true,
        "time_delay": 300,
        "type": "DELAY"
      }
    }
  },
  "description": "a graph demo",
  "func_vpc": {
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "graph_urn": "urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:graph:\u003cgraph_name\u003e",
  "name": "test-graph"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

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
