# ListWafGeoIpRule

查询区域封禁规则

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/waf/geoip-rule`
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
hcloud AAD ListWafGeoIpRule/v2 --cli-profile=profileName --domain_name=value --overseas_type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  items.[N].geoip
    string    地理位置
  items.[N].id
    string    id
  items.[N].name
    string    规则名称
  items.[N].overseas_type
    integer    防护区域，0-大陆，1-海外
  items.[N].timestamp
    integer    添加时间
  items.[N].white
    integer    防护动作 0-阻断，1-放行，2-仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "geoip": "BJ",
      "id": "5bee56fb-557a-4beb-8c2d-5750f7c20645",
      "name": 1,
      "overseas_type": 1,
      "timestamp": 60,
      "white": 42
    }
  ],
  "total": 49
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
