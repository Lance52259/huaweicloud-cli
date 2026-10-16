# ListModelProxies

列出所有模型代理。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/model-proxy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    **参数解释：**
    按网关ID过滤，支持多个ID（最多支持20个ID）。
    示例: id=id1&id=id2
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回的最大结果数。
    **约束限制：**
    不涉及。
    **取值范围：**
    整数类型，取值为1-100。
    **默认取值：**
    50
  --name
    optional    string    query    **参数解释：**
    按名称过滤模型代理，支持模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 2-40 个字符。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    整数类型，取值为0-100000。
    **默认取值：**
    0
  --tag_key_exists
    optional    array    query    **参数解释：**
    需要匹配的包含该标签名称的资源。
    **约束限制：**
    支持批量查询多个标签名，最多支持10个标签。
    **取值范围：**
    最小数量 1，最大数量 10。
    **默认取值：**
    不涉及。
  --tag_key_matches
    optional    array    query    **参数解释：**
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串。
    **约束限制：**
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复。
    **取值范围：**
    最小数量 1，最大数量 10。
    **默认取值：**
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释：**
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的交集。
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的并集。
    **约束限制：**
    不涉及。
    **取值范围：**
    允许的值为：
    - ALL
    - ANY
    **默认取值：**
    ALL
  --tag_value_matches
    optional    array    query    **参数解释：**
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，支持空字符串。
    **约束限制：**
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复。
    **取值范围：**
    最小数量 1，最大数量 10。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListModelProxies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListModelProxies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "tag_key_exists": [
      "value1"
    ],
    "tag_key_matches": [
      "value1"
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      "value1"
    ]
  }
}
```

```bash
hcloud AgentArts ListModelProxies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_proxies.[N].gateway_id
    string    **参数解释：**
    模型代理的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  model_proxies.[N].name
    string    **参数解释：**
    网关名称。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
  model_proxies.[N].description
    string    **参数解释：**
    网关的详细描述。
    **取值范围：**
    长度为 0-1000 个字符。
  model_proxies.[N].endpoint_url
    string    **参数解释：**
    访问模型代理的 URL 端点。
    **取值范围：**
    长度为 1-512 个字符。
    - 示例：https://gateway-fo2ao8pg-beta1-gw-gu2geoldgz.cn-southwest-301.huaweicloud-agentarts.com
  model_proxies.[N].inbound_authorizer_type
    string    **参数解释：**
    入站认证类型。
    **取值范围：**
    - `iam`: 使用 IAM 认证
    - `api_key`: 使用 API 密钥认证
  model_proxies.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  model_proxies.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  model_proxies.[N].created_at
    string    **参数解释：**
    模型代理创建时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  model_proxies.[N].updated_at
    string    **参数解释：**
    模型代理最后更新时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  size
    integer    **参数解释：**
    当前页返回的模型代理数量。
    **取值范围：**
    取值 0-100。
  total
    integer    **参数解释：**
    模型代理总数。
    **取值范围：**
    取值 0-1000000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "model_proxies": [
    {
      "created_at": "2022-11-09 16:37:24",
      "description": "我的模型代理",
      "endpoint_url": "https//example.com",
      "gateway_id": "aaac0463-8b28-46c5-87ba-6267295ffc57",
      "inbound_authorizer_type": "iam",
      "name": "my-gateway",
      "updated_at": "2022-11-09 16:37:24"
    }
  ],
  "size": 1,
  "total": 1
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
