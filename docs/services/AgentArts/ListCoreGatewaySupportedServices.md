# ListCoreGatewaySupportedServices

当选择云服务Open API类型的target时，获取支持的主力核心服务列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/gateway-supported-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts ListCoreGatewaySupportedServices --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  supported_services.[N].name
    string    **参数解释：**
    网关支持的主力核心服务名称英文缩写。
    **取值范围：**
    长度为1-36个字符。
  supported_services.[N].description_zh
    string    **参数解释：**
    网关支持的主力核心服务中文名称。
    **取值范围：**
    长度为1-36个字符。
  supported_services.[N].description_en
    string    **参数解释：**
    网关支持的主力核心服务英文名称。
    **取值范围：**
    长度为1-36个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "supported_services": [
    {
      "description_en": "Elastic Cloud Server",
      "description_zh": "弹性云服务器",
      "name": "ECS"
    }
  ]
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
