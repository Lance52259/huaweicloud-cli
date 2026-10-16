# ShowCustomModelProvider

获取模型提供商详情。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/custom-model-providers/{{custom_model_provider_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --custom_model_provider_id
    required    string    path    **参数解释：**
    模型提供商ID。
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowCustomModelProvider --cli-profile=profileName --custom_model_provider_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释：**
    模型提供商名称。
    **约束限制：**
    账户下模型提供商名称唯一（不区分大小写）。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
    **默认取值：**
    不涉及。
  base_url
    string    **参数解释：**
    模型提供商的默认API基础地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1-2048个字符。以https://开头的完整URL。
    **默认取值：**
    不涉及。
  credential_configuration.provider_configuration.credential_provider_type
    string    **参数解释：**
    凭证提供者类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `iam`: 使用网关 IAM 角色。
    - `api_key`: 使用 API 密钥。
    **默认取值：**
    不涉及。
  credential_configuration.provider_configuration.credential_provider.api_key_credential_provider.provider_name
    string    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  credential_configuration.provider_configuration.credential_provider.api_key_credential_provider.credential_location
    string    **参数解释：**
    凭证传递位置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `header`: 通过 HTTP 请求头传递 API 密钥
    - `query`: 通过 URL 查询参数传递 API 密钥
    **默认取值：**
    不涉及。
  credential_configuration.provider_configuration.credential_provider.api_key_credential_provider.credential_parameter_name
    string    **参数解释：**
    凭证参数名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    Authorization。
  credential_configuration.provider_configuration.credential_provider.api_key_credential_provider.credential_prefix
    string    **参数解释：**
    凭证前缀（如 "Bearer "）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-64 个字符。
    **默认取值：**
    不涉及。
  credential_configuration.provider_configuration.credential_provider.iam_credential_provider.provider_name
    string    **参数解释：**
    凭证提供者名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-56 个字符，由字母、数字、下划线或短横线组成的、长度为1到56个字符的字符串，符合正则条件^[a-zA-Z0-9_-]{1,56}$。
    **默认取值：**
    不涉及。
  network_configuration.network_mode
    string    网络模式。
  network_configuration.vpc_config.vpc_id
    string    VPC ID。
  network_configuration.vpc_config.subnet_id
    string    子网ID。
  network_configuration.vpc_config.security_group_ids.[N]
    array<string>    安全组ID列表。
  description
    string    **参数解释：**
    模型的详细描述。
    **取值范围：**
    长度为 0-1000 个字符。
  tags.[N]
    array<string>    **参数解释：**
    资源标签列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    数组长度为 0-20。
    **默认取值：**
    不涉及。
  id
    string    **参数解释：**
    模型提供商ID。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  created_at
    string    **参数解释：**
    模型提供商创建时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  updated_at
    string    **参数解释：**
    模型提供商最后更新时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  gateways.[N].id
    string    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“托管与运行 > 网关”，进入网关界面。
    2. 在网关列表中“网关名称/ID”处复制网关ID即可。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  gateways.[N].name
    string    **参数解释：**
    网关名称。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
  gateways.[N].endpoint_url
    string    **参数解释：**
    访问网关的 URL 端点。
    **取值范围：**
    长度为 1-512 个字符。
    - 示例：https://gateway-fo2ao8pg-beta1-gw-gu2geoldgz.cn-southwest-301.huaweicloud-agentarts.com
  gateways.[N].inbound_authorizer_type
    string    **参数解释：**
    入站认证类型。
    **取值范围：**
    - `iam`: 使用 IAM 认证
    - `api_key`: 使用 API 密钥认证
  gateways.[N].workload_identity_urn
    string    **参数解释：**
    工作负载标识的统一资源名称，格式为''agentIdentity:\<region-id>:\<account-id>:workloadIdentity:gateway_\<gateway-name>''。
    **取值范围：**
    长度为 1-200 个字符。
  gateways.[N].log_delivery_configuration.enabled
    boolean    是否启用日志。
  gateways.[N].log_delivery_configuration.log_group_id
    string    LTS日志组ID。
  gateways.[N].log_delivery_configuration.log_stream_id
    string    LTS日志流ID。
  gateways.[N].agent_gateway_id
    string    **参数解释：**
    AgentGateway ID，关联底层 AgentGateway 实例。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  gateways.[N].description
    string    **参数解释：**
    详细描述。
    **取值范围：**
    长度为 1-1000 个字符。
  gateways.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  gateways.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_url": [
    "https//example.com/v1"
  ],
  "created_at": "2022-11-09 16:37:24",
  "credential_configuration": {
    "provider_configuration": {
      "credential_provider": {
        "iam_credential_provider": {
          "provider_name": "my-secret-provider"
        }
      },
      "credential_provider_type": "iam"
    }
  },
  "description": "我的 MCP 网关",
  "gateways": [
    {
      "endpoint_url": "https://gateway-fo2ao8pg-beta1-gw-gu2geoldgz.cn-southwest-301.huaweicloud-agentarts.com",
      "id": "bbac0463-8b28-46c5-87ba-6267295ffc57",
      "inbound_authorizer_type": "api_key",
      "name": "test",
      "workload_identity_urn": "agentIdentity:cn-north-4:3226a8d8-39a9-445e-949f-04e3d679f668:workloadIdentity:gateway_example-gateway"
    }
  ],
  "id": "aaac0463-8b28-46c5-87ba-6267295ffc57",
  "name": "my-provider",
  "network_configuration": {
    "network_mode": "public"
  },
  "tags": [
    {
      "key": "Environment",
      "value": "production"
    },
    {
      "key": "Team",
      "value": "ai-platform"
    }
  ],
  "updated_at": "2022-11-09 16:37:24"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "请求参数错误",
  "error_reason": "请求参数错误",
  "error_suggestion": "根据接口返回的具体原因修改请求参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000300",
  "error_msg": "认证信息无法识别",
  "error_reason": "认证信息无法识别",
  "error_suggestion": "使用正确的认证信息访问"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "权限不足，拒绝访问"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000200",
  "error_msg": "没有权限执行该操作",
  "error_reason": "没有权限执行该操作",
  "error_suggestion": "请检查权限是否配置正确"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000400",
  "error_msg": "请求过于频繁，请稍后重试",
  "error_reason": "请求过于频繁，请稍后重试",
  "error_suggestion": "稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "服务连接超时",
  "error_reason": "服务连接超时",
  "error_suggestion": "请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
