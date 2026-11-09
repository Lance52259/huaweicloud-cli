# UpdateCoreCodeInterpreter

该API用于更新代码解释器配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/code-interpreters/{{code_interpreter_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --code_interpreter_id
    required    string    path    **参数解释：**
    代码解释器ID，可通过[查询代码解释器列表](https://support.huaweicloud.com/api-agentarts/ListCoreCodeInterpreters.html)接口获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    符合UUID正则^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
    **默认取值：**
    不涉及。
  --observability.logs.enabled
    optional    boolean    body    **参数解释：**
    是否开启日志采集。
    - 未开启，工具运行过程产生的日志无法上报至云日志服务(LTS)。
    - 开启后，工具运行过程产生的日志会上报至云日志服务(LTS)。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    - true打开。
    - false关闭。
    
    **默认取值：**
    false。
  --observability.logs.group_id
    optional    string    body    **参数解释：**
    工具的日志组ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  --observability.logs.stream_id
    optional    string    body    **参数解释：**
    工具的日志流ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  --observability.metrics.enabled
    optional    boolean    body    **参数解释：**
    是否开启自定义指标采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  --observability.metrics.instance_id
    optional    string    body    **参数解释：**
    自定义指标实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  --observability.tracing.enabled
    optional    boolean    body    **参数解释：**
    是否开启调用链采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  --observability.tracing.service_group
    optional    string    body    **参数解释：**
    调用链服务组名。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    不能为空，且单个资源标签键不能重复。
    **取值范围：**
    符合规则^((?!\s)(?!_sys_)[\p{L}\p{Z}\p{N}_.:\/=+\-@]*)(?<!\s)$，即可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格，且不能以_sys_开头，且长度在1到128之间。
    **默认取值：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    符合规则^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$，即可以包含任意语种的字母、数字和空格，以及_.:/=+-@字符，且长度不能超过255个字符。
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateCoreCodeInterpreter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreCodeInterpreter --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "observability": {
      "logs": {
        "enabled": true,
        "group_id": "xx-xx",
        "stream_id": "end_user_lts_stream"
      },
      "metrics": {
        "enabled": true,
        "instance_id": "xx-xx"
      },
      "tracing": {
        "enabled": true,
        "service_group": "app-user"
      }
    },
    "tags": [
      {
        "key": "environment",
        "value": "production"
      }
    ]
  },
  "path": {
    "code_interpreter_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateCoreCodeInterpreter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    工具ID。
    **取值范围：**
    符合UUID规则^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$的36位字符串。
  name
    string    **参数解释：**
    工具的名称。
    **取值范围：**
    符合正则^[a-z][a-z0-9-]{0,38}[a-z0-9]$，即必须以小写字母开头，小写字母或数字结尾，中间可包含数字、小写字母、中划线，字符长度必须在2-40个字符之间。
  description
    string    **参数解释：**
    工具的描述。
    **取值范围：**
    任意字符，长度不能超过4096个字符
  created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    ISO 8601格式的时间字符串，例如：2026-04-09T08:29:59.922+00:00。
  updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    ISO 8601格式的时间字符串，例如：2026-04-09T08:29:59.922+00:00。
  execution_agency_name
    string    **参数解释：**
    为工具提供访问云服务的权限的IAM委托名。
    **取值范围：**
    IAM委托名长度必须在1-64个字符之间，字符规则以IAM服务校验规则为准。
  agent_gateway_id
    string    **参数解释：**
    工具入口的AgentGateway的ID。
    **取值范围：**
    符合UUID规则 ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
  workload_identity.urn
    string    工作负载身份的URN。
  access_endpoint
    string    **参数解释：**
    访问域名。
    **取值范围：**
    不涉及。
  observability.logs.enabled
    boolean    **参数解释：**
    是否开启日志采集。
    - 未开启，工具运行过程产生的日志无法上报至云日志服务(LTS)。
    - 开启后，工具运行过程产生的日志会上报至云日志服务(LTS)。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    - true打开。
    - false关闭。
    
    **默认取值：**
    false。
  observability.logs.group_id
    string    **参数解释：**
    工具的日志组ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  observability.logs.stream_id
    string    **参数解释：**
    工具的日志流ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  observability.metrics.enabled
    boolean    **参数解释：**
    是否开启自定义指标采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  observability.metrics.instance_id
    string    **参数解释：**
    自定义指标实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  observability.tracing.enabled
    boolean    **参数解释：**
    是否开启调用链采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  observability.tracing.service_group
    string    **参数解释：**
    调用链服务组名。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  tags.[N].key
    string    **参数解释：**
    标签键。
    **约束限制：**
    不能为空，且单个资源标签键不能重复。
    **取值范围：**
    符合规则^((?!\s)(?!_sys_)[\p{L}\p{Z}\p{N}_.:\/=+\-@]*)(?<!\s)$，即可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格，且不能以_sys_开头，且长度在1到128之间。
    **默认取值：**
    不涉及。
  tags.[N].value
    string    **参数解释：**
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    符合规则^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$，即可以包含任意语种的字母、数字和空格，以及_.:/=+-@字符，且长度不能超过255个字符。
    **默认取值：**
    不涉及
  status
    string    **参数解释：**
    工具状态。
    **取值范围：**
    - RUNNING：运行中。
    - DELETING：删除中。
    - DELETE_FAILED：删除失败。
  updated_by
    string    **参数解释：**
    更新用户。
    **取值范围：**
    更新用户的IAM用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_endpoint": "accessEndpoint_demo",
  "created_at": "2026-03-21T08:14:23.252+00:00",
  "description": "cccx",
  "execution_agency_name": "agent-evol-swr",
  "id": "9ca9f2a6-18e4-xxxx-xxxx-8c21e978a1ad",
  "name": "vvvv",
  "observability": {
    "logs": {
      "enabled": false
    }
  },
  "tags": [
    {
      "key": "a",
      "value": "b"
    }
  ],
  "updated_at": "2026-04-09T11:21:07.765+00:00",
  "updated_by": "6f80301edacc43728bf47b6a6484d512",
  "workload_identity": {
    "urn": "urn_demo"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.04000401",
  "error_msg": "Authentication failed: invalid token."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": {
    "error_code": "XXX",
    "error_msg": "XXXX"
  },
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.04000403",
  "error_msg": "Authentication failed: you have no permission of XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.04000404",
  "error_msg": "resource xxx not exist"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.04000429",
  "error_msg": "The interface has been limited."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.04000500",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
