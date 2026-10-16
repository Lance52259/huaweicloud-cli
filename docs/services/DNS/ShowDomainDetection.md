# ShowDomainDetection

查询公网域名的域名诊断。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/zones/{{zone_id}}/detection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --domain_name
    required    string    query    待诊断记录集的名称。
  --type
    optional    string    query    **参数解释：**
    待诊断记录集的类型。
    **取值范围：**
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
```

## 请求示例

```bash
hcloud DNS ShowDomainDetection --cli-profile=profileName --zone_id=value --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_name
    string    待诊断记录集的名称。
  type
    string    **参数解释：**
    待诊断记录集的类型。
    **取值范围：**
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
  status
    string    **参数解释：**
    域名诊断状态。
    **取值范围：**
    - OK：解析成功
    - FAILED：whois查询失败
    - NOT_REGISTERED：通过whois查询，域名未注册
    - CANNOT_RESOLVE：通过whois查询，域名无法解析
    - NOT_HWDNS：未托管在华为云
    - NO_WEBSITE_RECORD：未配置网站解析记录
    - NO_EMAIL_RECORD：未配置邮箱解析记录
    - NO_DEFAULT_VIEW：未配置默认解析
    - NOT_EFFECT：权威服务器未生效
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_name": "pop3.example.com.",
  "status": "OK",
  "type": "TXT"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
