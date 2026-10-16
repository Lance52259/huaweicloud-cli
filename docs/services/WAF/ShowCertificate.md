# ShowCertificate

查询证书

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/certificate/{{certificate_id}}`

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
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
```

## 请求示例

```bash
hcloud WAF ShowCertificate --cli-profile=profileName --project_id=value --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书ID
  name
    string    证书名
  content
    string    证书文件，PEM编码
  key
    string    证书私钥，PEM编码
  expire_time
    integer    证书过期时间戳
  exp_status
    integer    **参数解释：**
    证书过期状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0:未过期
     - 1:已过期
     - 2:即将过期（证书将在一个月内过期）
    
    **默认取值：**
    不涉及
  timestamp
    integer    证书上传时间戳
  bind_host.[N].id
    string    域名ID
  bind_host.[N].hostname
    string    域名
  bind_host.[N].waf_type
    string    域名对应模式：cloud（云模式）/premium（独享模式）
  bind_host.[N].mode
    string    仅独享模式涉及特殊域名模式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bind_host": [
    {
      "hostname": "www.demo.com",
      "id": "978b411657624c2db069cd5484195d1c",
      "waf_type": "cloud"
    }
  ],
  "content": "-----BEGIN CERTIFICATE-----\n****\n-----END CERTIFICATE-----\n",
  "expire_time": 1596865564000,
  "id": "6e2be127b79f4a418414952ad5d8c59f",
  "key": "-----BEGIN RSA PRIVATE KEY-----\n****\n-----END RSA PRIVATE KEY-----\n",
  "name": "certificatename94319",
  "timestamp": 1650595334578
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
