# ShowDomainQuota

查询租户在DNS服务下的资源配额，包括公网域名配额、内网域名配额、记录集配额、反向解析配额、自定义线路配额、线路分组配额、入站终端节点配额、出站终端节点配额、转发规则配额等。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/quotamg/dns/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    query    租户ID。
```

## 请求示例

```bash
hcloud DNS ShowDomainQuota --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].quota_key
    string    **参数解释：**
    资源类型。
    **取值范围：**
    - zone：公网域名配额
    - private_zone：内网域名配额
    - record_set：记录集配额
    - url_record：显性/隐性URL记录集配额
    - ptr_record：反向解析配额
    - custom_line：自定义线路配额
    - line_group：线路分组配额
    - inbound_endpoint：入站终端节点配额
    - outbound_endpoint：出站终端节点配额
    - resolver_rule：转发规则配额
  quotas.[N].quota_limit
    integer    资源配额的最大值。
  quotas.[N].used
    integer    配额已使用数量。
  quotas.[N].unit
    string    配额统计单位，取固定值“count”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota_key": "zone",
      "quota_limit": 50,
      "unit": "count",
      "used": 30
    },
    {
      "quota_key": "record_set",
      "quota_limit": 500,
      "unit": "count",
      "used": 300
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
