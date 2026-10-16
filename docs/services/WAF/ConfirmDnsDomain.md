# ConfirmDnsDomain

查询用户托管在云解析上的域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/dns-domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF ConfirmDnsDomain --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  next_marker
    string    dns标识
  items.[N].id
    string    dns-id
  items.[N].domain
    string    域名
  items.[N].servers.[N].type
    string    类型
  items.[N].servers.[N].address
    string    地址
  items.[N].protect_port
    string    防护端口
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "domain": "www.example-shop.com",
      "id": "dns-domain-001",
      "protect_port": "80,443",
      "servers": [
        {
          "address": "103.21.244.12",
          "type": "A"
        },
        {
          "address": "103.21.244.13",
          "type": "A"
        },
        {
          "address": "2408:871a:2000:1001::12",
          "type": "AAAA"
        }
      ]
    }
  ],
  "next_marker": "eyJtb2RhcmVyIjoiMjAyNC0wNi0wMV8xMDowMDowMCJ9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
