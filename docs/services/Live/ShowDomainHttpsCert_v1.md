# ShowDomainHttpsCert

查询指定域名的https证书配置

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/guard/https-cert`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    query    直播播放域名
```

## 请求示例

1. 执行 `hcloud Live ShowDomainHttpsCert/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowDomainHttpsCert/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live ShowDomainHttpsCert/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_format
    string    证书格式，默认为PEM，当前只支持PEM格式
  certificate
    string    证书内容
  certificate_key
    string    私钥内容
  force_redirect
    boolean    是否开启重定向，默认false
  gm_certificate.source
    string    证书来源， 可选,  scm: 云证书管理服务，user：默认，用户自有
  gm_certificate.cert_name
    string    SCM证书名， 可选
  gm_certificate.cert_id
    string    SCM证书ID, 证书来源为scm时必选
  gm_certificate.sign_certificate
    string    国密签名证书内容
  gm_certificate.sign_certificate_key
    string    国密签名私钥内容
  gm_certificate.enc_certificate
    string    国密加密证书内容
  gm_certificate.enc_certificate_key
    string    国密加密私钥内容
  tls_certificate.source
    string    证书来源， 可选,  scm: 云证书管理服务，user：默认，用户自有
  tls_certificate.cert_name
    string    SCM证书名， 证书来源为scm时可选
  tls_certificate.cert_id
    string    SCM证书ID, 证书来源为scm时必选
  tls_certificate.certificate
    string    证书内容，证书来源为user时必选
  tls_certificate.certificate_key
    string    私钥内容，证书来源为user时必选
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate": "",
  "certificate_format": "PEM",
  "certificate_key": "",
  "force_redirect": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LIVE.100011003",
  "error_msg": "Unauthorized access to the interface, please contact the main account administrator to open the interface permissions"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
