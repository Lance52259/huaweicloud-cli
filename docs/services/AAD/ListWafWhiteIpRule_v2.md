# ListWafWhiteIpRule

防护策略web-cc黑白名单-查询黑白名单规则

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/waf/blackwhite-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名
  --overseas_type
    required    integer    query    防护区域，0-大陆，1-海外
```

## 请求示例

```bash
hcloud AAD ListWafWhiteIpRule/v2 --cli-profile=profileName --domain_name=value --overseas_type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  black.[N].id
    string    id
  black.[N].type
    integer    0-黑名单，1-白名单
  black.[N].ip
    string    ip
  black.[N].domain_id
    string    域名id
  white.[N].id
    string    id
  white.[N].type
    integer    0-黑名单，1-白名单
  white.[N].ip
    string    ip
  white.[N].domain_id
    string    域名id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "black": [
    {
      "domain_id": "string",
      "id": "string",
      "ip": "string",
      "type": 23
    }
  ],
  "total": 37,
  "white": [
    {
      "domain_id": "string",
      "id": "string",
      "ip": "string",
      "type": 23
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
