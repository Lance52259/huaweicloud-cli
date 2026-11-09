# CreateCoreGatewayTarget

为指定网关创建目标服务。目标服务定义了网关可以连接的端点。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/gateways/{{gateway_id}}/targets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --gateway_id
    required    string    path    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“开发中心 > 组件库 ”，选择“网关”页签。
    2. 在网关列表中“网关名称/ID”处复制网关ID即可。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    目标服务名称。
    **约束限制：**
    必须以字母或数字开头和结尾，同一网关内目标服务名称唯一。
    **取值范围：**
    长度为 1-50 个字符，匹配以字母数字开头和结尾、中间可含0到48个字母数字或短横线的字符串，符合正则条件^[a-zA-Z0-9]\([a-zA-Z0-9-]{0,48}[a-zA-Z0-9])?$。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.api_key_credential_provider.credential_location
    optional    string    body    **参数解释：**
    凭证传递位置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `header`: 通过 HTTP 请求头传递 API 密钥
    - `query`: 通过 URL 查询参数传递 API 密钥
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.api_key_credential_provider.credential_parameter_name
    optional    string    body    **参数解释：**
    凭证参数名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    Authorization。
  --credential_provider_configuration.credential_provider.api_key_credential_provider.credential_prefix
    optional    string    body    **参数解释：**
    凭证前缀（如 "Bearer "）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.api_key_credential_provider.provider_name
    optional    string    body    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.iam_credential_provider.provider_name
    optional    string    body    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.oauth_credential_provider.custom_parameters.{*}
    optional    string    body    **参数解释：**
    自定义参数，键值对形式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 键：遵循 RFC 3986 URL 查询参数规范，最大长度 64，不允许为空
    - 值：支持任意可打印 ASCII 字符，最大长度 255，可以为空
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.oauth_credential_provider.default_return_url
    optional    string    body    **参数解释：**
    默认返回 URL。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-2048，匹配由单词字符组成的协议名、冒号、零到两个斜杠，以及后续非空白字符序列的字符串，符合正则条件\w+:(/?/?)[^\s]+。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.oauth_credential_provider.grant_type
    optional    string    body    **参数解释：**
    OAuth 授权类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `client_credentials`: 适用于服务器到服务器通信
    - `authorization_code`: 适用于需要用户授权的应用
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.oauth_credential_provider.provider_name
    optional    string    body    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider.oauth_credential_provider.scopes.[N]
    optional    array<string>    body    **参数解释：**
    OAuth 作用域列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    数组长度为 0-100。
    **默认取值：**
    不涉及。
  --credential_provider_configuration.credential_provider_type
    optional    string    body    **参数解释：**
    凭证提供者类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `iam`: 使用网关 IAM 角色（目前暂不支持）
    - `oauth`: 使用 OAuth 2.0
    - `api_key`: 使用 API 密钥
    - `none`: 无认证
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    目标服务描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-200 个字符。
    **默认取值：**
    不涉及。
  --target_configuration.cloud_service_open_api.payload
    optional    string    body    OpenAPI规范文档内容（JSON或YAML格式的内联内容）。
  --target_configuration.dedicated_gateway_api.obs.bucket_name
    optional    string    body    **参数解释：**
    OBS 桶名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 3-63 个字符，匹配单个小写字母或数字，或者以字母数字开头和结尾、中间可含1到61个小写字母/数字/点/短横线的字符串，符合正则条件^[a-z0-9]\([a-z0-9.-]{1,61}[a-z0-9])?$。
    **默认取值：**
    不涉及。
  --target_configuration.dedicated_gateway_api.obs.object_key
    optional    string    body    **参数解释：**
    OBS 对象键名（文件路径）：
    - 示例：specs/petstore.yaml
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1024 个字符。
    **默认取值：**
    不涉及。
  --target_configuration.dedicated_gateway_api.payload
    optional    string    body    **参数解释：**
    OpenAPI 规范文档内容（JSON 或 YAML 格式的内联内容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1048576 个字符。
    **默认取值：**
    不涉及。
  --target_configuration.inference.endpoint
    optional    string    body    推理提供者的HTTPS端点。
  --target_configuration.inference.model_mapping.provider_prefix.separator
    optional    string    body    分隔符。
  --target_configuration.inference.model_mapping.provider_prefix.strip
    optional    boolean    body    是否去除前缀。
  --target_configuration.inference.operations.[N].models.[N]
    optional    array<string>    body    该操作支持的模型列表。
  --target_configuration.inference.operations.[N].path
    optional    string    body    推理操作的请求路径。
  --target_configuration.mcp_server.endpoint
    optional    string    body    **参数解释：**
    MCP服务器端点 URL。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-512个字符，匹配以 https:// 开头的任意字符串，符合正则条件https://.*。
    **默认取值：**
    不涉及。
  --target_configuration.mcp_server.server_type
    optional    string    body    **参数解释：**
    MCP 服务器类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `sse`: 使用 Server-Sent Events 长连接
    - `streamable_http`: 使用可流式 HTTP 请求
    **默认取值：**
    不涉及。
  --target_configuration.openapi.obs.bucket_name
    optional    string    body    **参数解释：**
    OBS 桶名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 3-63 个字符，匹配单个小写字母或数字，或者以字母数字开头和结尾、中间可含1到61个小写字母/数字/点/短横线的字符串，符合正则条件^[a-z0-9]\([a-z0-9.-]{1,61}[a-z0-9])?$。
    **默认取值：**
    不涉及。
  --target_configuration.openapi.obs.object_key
    optional    string    body    **参数解释：**
    OBS 对象键名（文件路径）：
    - 示例：specs/petstore.yaml
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1024 个字符。
    **默认取值：**
    不涉及。
  --target_configuration.openapi.payload
    optional    string    body    **参数解释：**
    OpenAPI 规范文档内容（JSON 或 YAML 格式的内联内容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1048576 个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateCoreGatewayTarget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateCoreGatewayTarget --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "credential_provider_configuration": {
      "credential_provider": {
        "api_key_credential_provider": {
          "credential_location": "header",
          "credential_parameter_name": "string",
          "credential_prefix": "string",
          "provider_name": "string"
        },
        "iam_credential_provider": {
          "provider_name": "string"
        },
        "oauth_credential_provider": {
          "custom_parameters": {
            "{*}": "value"
          },
          "default_return_url": "string",
          "grant_type": "client_credentials",
          "provider_name": "string",
          "scopes": [
            {}
          ]
        }
      },
      "credential_provider_type": "iam"
    },
    "description": "string",
    "name": "string",
    "target_configuration": {
      "cloud_service_open_api": {
        "payload": "string"
      },
      "dedicated_gateway_api": {
        "obs": {
          "bucket_name": "string",
          "object_key": "string"
        },
        "payload": "string"
      },
      "inference": {
        "endpoint": "string",
        "model_mapping": {
          "provider_prefix": {
            "separator": ".",
            "strip": true
          }
        },
        "operations": [
          {
            "models": [
              {}
            ],
            "path": "string"
          }
        ]
      },
      "mcp_server": {
        "endpoint": "string",
        "server_type": "sse"
      },
      "openapi": {
        "obs": {
          "bucket_name": "string",
          "object_key": "string"
        },
        "payload": "string"
      }
    }
  },
  "path": {
    "gateway_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateCoreGatewayTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  target.target_id
    string    **参数解释：**
    目标服务的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  target.gateway_id
    string    **参数解释：**
    所属网关的标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  target.name
    string    **参数解释：**
    目标服务名称。
    **取值范围：**
    长度为 1-50 个字符，匹配以字母数字开头和结尾、中间可含0到48个字母数字或短横线的字符串，符合正则条件^[a-zA-Z0-9]\([a-zA-Z0-9-]{0,48}[a-zA-Z0-9])?$。
  target.description
    string    **参数解释：**
    目标服务描述。
    **取值范围：**
    长度为 1-200 个字符。
  target.status
    string    **参数解释：**
    目标服务状态。
    **取值范围：**
    - `creating`: 创建中
    - `updating`: 更新中
    - `ready`: 就绪可用
    - `failed`: 失败
    - `deleting`: 删除中
    - `synchronize_pending`: 等待同步中
    - `synchronizing`: 同步中
    - `active`: 在线
    - `inactive`: 离线
  target.inactive_reason
    string    **参数解释：**
    目标服务离线状态原因。
    **取值范围：**
    长度为 1-100 个字符。
  target.target_type
    string    **参数解释：**
    目标服务类型。
    **取值范围：**
    - `mcp_server`: MCP 服务器
    - `openapi`: 基于 OpenAPI 规范的 REST API
  target.target_configuration.mcp_server.endpoint
    string    **参数解释：**
    MCP服务器端点 URL。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-512个字符，匹配以 https:// 开头的任意字符串，符合正则条件https://.*。
    **默认取值：**
    不涉及。
  target.target_configuration.mcp_server.server_type
    string    **参数解释：**
    MCP 服务器类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `sse`: 使用 Server-Sent Events 长连接
    - `streamable_http`: 使用可流式 HTTP 请求
    **默认取值：**
    不涉及。
  target.target_configuration.openapi.payload
    string    **参数解释：**
    OpenAPI 规范文档内容（JSON 或 YAML 格式的内联内容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1048576 个字符。
    **默认取值：**
    不涉及。
  target.target_configuration.openapi.obs.bucket_name
    string    **参数解释：**
    OBS 桶名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 3-63 个字符，匹配单个小写字母或数字，或者以字母数字开头和结尾、中间可含1到61个小写字母/数字/点/短横线的字符串，符合正则条件^[a-z0-9]\([a-z0-9.-]{1,61}[a-z0-9])?$。
    **默认取值：**
    不涉及。
  target.target_configuration.openapi.obs.object_key
    string    **参数解释：**
    OBS 对象键名（文件路径）：
    - 示例：specs/petstore.yaml
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1024 个字符。
    **默认取值：**
    不涉及。
  target.target_configuration.dedicated_gateway_api.payload
    string    **参数解释：**
    OpenAPI 规范文档内容（JSON 或 YAML 格式的内联内容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1048576 个字符。
    **默认取值：**
    不涉及。
  target.target_configuration.dedicated_gateway_api.obs.bucket_name
    string    **参数解释：**
    OBS 桶名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 3-63 个字符，匹配单个小写字母或数字，或者以字母数字开头和结尾、中间可含1到61个小写字母/数字/点/短横线的字符串，符合正则条件^[a-z0-9]\([a-z0-9.-]{1,61}[a-z0-9])?$。
    **默认取值：**
    不涉及。
  target.target_configuration.dedicated_gateway_api.obs.object_key
    string    **参数解释：**
    OBS 对象键名（文件路径）：
    - 示例：specs/petstore.yaml
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-1024 个字符。
    **默认取值：**
    不涉及。
  target.target_configuration.cloud_service_open_api.payload
    string    OpenAPI规范文档内容（JSON或YAML格式的内联内容）。
  target.target_configuration.inference.endpoint
    string    推理提供者的HTTPS端点。
  target.target_configuration.inference.operations.[N].path
    string    推理操作的请求路径。
  target.target_configuration.inference.operations.[N].models.[N]
    array<string>    该操作支持的模型列表。
  target.target_configuration.inference.model_mapping.provider_prefix.separator
    string    分隔符。
  target.target_configuration.inference.model_mapping.provider_prefix.strip
    boolean    是否去除前缀。
  target.credential_provider_configuration.credential_provider_type
    string    **参数解释：**
    凭证提供者类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `iam`: 使用网关 IAM 角色（目前暂不支持）
    - `oauth`: 使用 OAuth 2.0
    - `api_key`: 使用 API 密钥
    - `none`: 无认证
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.api_key_credential_provider.provider_name
    string    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.api_key_credential_provider.credential_location
    string    **参数解释：**
    凭证传递位置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `header`: 通过 HTTP 请求头传递 API 密钥
    - `query`: 通过 URL 查询参数传递 API 密钥
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.api_key_credential_provider.credential_parameter_name
    string    **参数解释：**
    凭证参数名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    Authorization。
  target.credential_provider_configuration.credential_provider.api_key_credential_provider.credential_prefix
    string    **参数解释：**
    凭证前缀（如 "Bearer "）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.oauth_credential_provider.provider_name
    string    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.oauth_credential_provider.grant_type
    string    **参数解释：**
    OAuth 授权类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `client_credentials`: 适用于服务器到服务器通信
    - `authorization_code`: 适用于需要用户授权的应用
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.oauth_credential_provider.scopes.[N]
    array<string>    **参数解释：**
    OAuth 作用域列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    数组长度为 0-100。
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.oauth_credential_provider.default_return_url
    string    **参数解释：**
    默认返回 URL。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-2048，匹配由单词字符组成的协议名、冒号、零到两个斜杠，以及后续非空白字符序列的字符串，符合正则条件\w+:(/?/?)[^\s]+。
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.oauth_credential_provider.custom_parameters.{*}
    string    **参数解释：**
    自定义参数，键值对形式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 键：遵循 RFC 3986 URL 查询参数规范，最大长度 64，不允许为空
    - 值：支持任意可打印 ASCII 字符，最大长度 255，可以为空
    **默认取值：**
    不涉及。
  target.credential_provider_configuration.credential_provider.iam_credential_provider.provider_name
    string    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  target.created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  target.updated_at
    string    **参数解释：**
    最后更新时间。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "target": {
    "created_at": "2024-01-15T10:30:00Z",
    "credential_provider_configuration": {
      "credential_provider": {
        "api_key_credential_provider": {
          "credential_location": "header",
          "credential_parameter_name": "X-API-Key",
          "provider_name": "my-secret-provider"
        }
      },
      "credential_provider_type": "api_key"
    },
    "description": "我的目标服务",
    "gateway_id": "b2fc0463-8b28-46c5-87ba-6267295ffc57",
    "name": "my-target",
    "status": "ready",
    "target_configuration": {
      "mcp_server": {
        "endpoint": "https://example.com/mcp",
        "server_type": "sse"
      }
    },
    "target_id": "6960fa91-d304-4a01-94c4-90c03bf3df14",
    "target_type": "mcp_server",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "请求体格式不正确"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.02000403",
      "error_msg": "缺少目标创建权限"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000102",
  "error_msg": "网关未找到"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "内部服务器错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
