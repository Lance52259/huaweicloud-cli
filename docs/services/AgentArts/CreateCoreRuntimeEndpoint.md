# CreateCoreRuntimeEndpoint

该接口用于为某一个具体的Agent运行时创建访问方式，支持为该访问方式绑定版本以及对应的灰度策略。
**适用场景：**
某一个具体的Agent运行时存在多个版本，通过配置访问方式来指定调用某一个具体版本。
某一个具体的Agent运行时修改后需要进行灰度发布，通过配置访问方式，为老版本和新版本配置流量权重。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/runtimes/{{runtime_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --runtime_id
    required    string    path    运行时ID，用于唯一标识一个Agent运行时实例。
  --name
    required    string    body    **参数解释**:
    访问方式名称。
  --description
    optional    string    body    **参数解释**:
    描述信息。
  --routing_config.version_weights.[N].version_name
    optional    string    body    **参数解释**:
    版本名称。
  --routing_config.version_weights.[N].weight
    optional    number    body    **参数解释**:
    流量权重比例 (0.0 - 1.0)。
  --tags.[N].key
    optional    string    body    **参数解释**:
    标签键。
  --tags.[N].value
    optional    string    body    **参数解释**:
    标签值。
  --target_version_name
    optional    string    body    **参数解释**:
    目标版本名称。
```

## 请求示例

1. 执行 `hcloud AgentArts CreateCoreRuntimeEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateCoreRuntimeEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "routing_config": {
      "version_weights": [
        {
          "version_name": "value",
          "weight": 1
        }
      ]
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "target_version_name": "value"
  },
  "path": {
    "runtime_id": "value"
  }
}
```

```bash
hcloud AgentArts CreateCoreRuntimeEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  runtime_id
    string    **参数解释**:
    运行时ID。
  id
    string    **参数解释**:
    运行时访问方式ID。
  name
    string    **参数解释**:
    运行时访问方式名称。
  description
    string    **参数解释**:
    运行时访问方式描述。
  created_at
    string    **参数解释**:
    创建时间。
  updated_at
    string    **参数解释**:
    最后更新时间。
  target_version_name
    string    **参数解释**:
    目标版本名称。
  routing_config.version_weights.[N].version_name
    string    **参数解释**:
    版本名称。
  routing_config.version_weights.[N].weight
    number    **参数解释**:
    流量权重比例 (0.0 - 1.0)。
  tags.[N].key
    string    **参数解释**:
    标签键。
  tags.[N].value
    string    **参数解释**:
    标签值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "description": "string",
  "id": "string",
  "name": "string",
  "routing_config": {
    "version_weights": [
      {
        "version_name": "v1.0.0",
        "weight": 0
      }
    ]
  },
  "runtime_id": "string",
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "target_version_name": "string",
  "updated_at": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.03000404",
  "error_msg": "资源不存在：runtime_id为xxx的资源未找到"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.03000409",
  "error_msg": "资源冲突：已存在同名资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
