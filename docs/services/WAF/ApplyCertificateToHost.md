# ApplyCertificateToHost

绑定证书到域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/certificate/{{certificate_id}}/apply-to-hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    https证书id，您可以通过调用查询证书列表（ListCertificates）接口获取证书id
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
  --cloud_host_ids.[N]
    optional    array<string>    body    云模式HTTPS域名id，通过查询云模式防护域名列表（ListHost）接口获取
  --premium_host_ids.[N]
    optional    array<string>    body    独享模式HTTPS域名id，通过查询独享模式域名列表（ListPremiumHost）接口获取
```

## 请求示例

1. 执行 `hcloud WAF ApplyCertificateToHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ApplyCertificateToHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_host_ids": [
      {}
    ],
    "premium_host_ids": [
      {}
    ]
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF ApplyCertificateToHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书id
  name
    string    证书名
  timestamp
    integer    时间戳
  expire_time
    integer    过期时间
  bind_host.[N].id
    string    域名id
  bind_host.[N].hostname
    string    域名
  bind_host.[N].waf_type
    string    waf模式（分为云模式：cloud,独享模式：premium）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bind_host": [
    {
      "hostname": "www.demo.com",
      "id": "e350cf556da34adab1f017523d1c05ed",
      "waf_type": "cloud"
    }
  ],
  "expire_time": 1650794100000,
  "id": "3ac1402300374a63a05be68c641e92c8",
  "name": "www.abc.com",
  "timestamp": 1636343349139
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
