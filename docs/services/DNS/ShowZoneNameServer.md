# ShowZoneNameServer

查询域名当前DNS服务器地址及华为云提供的DNS服务器地址。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/public-zones/dns-servers/{{domain_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    **参数解释：**
    待查询的公网域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS ShowZoneNameServer --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  all_hw_dns
    boolean    **参数解释：**
    是否全部为华为云DNS服务器地址。
    **取值范围：**
    不涉及。
  include_hw_dns
    boolean    **参数解释：**
    是否包含华为云DNS服务器地址。 
    **取值范围：**
    不涉及。
  dns_servers.[N]
    array<string>    **参数解释：**
    DNS服务器地址。
    **取值范围：**
    不涉及。
  expected_dns_servers.[N]
    array<string>    **参数解释：**
    期望的DNS服务器地址。
    **取值范围：**
    不涉及。
  domain_name
    string    **参数解释：**
    公网域名。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_hw_dns": true,
  "dns_servers": [],
  "domain_name": "example.com.",
  "expected_dns_servers": [],
  "include_hw_dns": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
