# AssociateCertificateV2

如果创建API时，“定义API请求”使用HTTPS请求协议，那么在独立域名中需要添加SSL证书。
本章节主要介绍为特定域名绑定证书。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}/certificate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID
  --cert_content
    required    string    body    证书内容
  --name
    required    string    body    证书名称。长度为4 ~ 50位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以英文或中文开头。
  --private_key
    required    string    body    证书私钥
  --instance_id
    optional    string    body    所属实例ID，当type=instance时必填
  --trusted_root_ca
    optional    string    body    信任的根证书CA
    
    [暂不支持](tag:fcs;hcs;g42;Site)
  --type
    optional    string    body    证书可见范围
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA AssociateCertificateV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA AssociateCertificateV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cert_content": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
    "name": "cert_demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----THIS IS YOUR PRIVATE KEY-----END RSA PRIVATE KEY-----",
    "trusted_root_ca": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "type": "instance"
  },
  "path": {
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA AssociateCertificateV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url_domain
    string    自定义域名
  id
    string    自定义域名的编号
  status
    integer    CNAME解析状态
    - 1: 未解析
    - 2: 解析中
    - 3: 解析成功
    - 4: 解析失败
  min_ssl_version
    string    支持的最小SSL版本
  is_http_redirect_to_https
    boolean    是否开启http到https的重定向，false为关闭，true为开启，默认为false
  verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  ssl_name
    string    证书的名称
  ssl_id
    string    证书的编号
  ssl_infos.[N].ssl_id
    string    SSL证书编号
  ssl_infos.[N].ssl_name
    string    SSL证书名称
  ssl_infos.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  ssl_infos.[N].type
    string    证书可见范围：
    - instance：当前实例
    - global：全局
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": " f6bb84ccf1c34035878aa51b7253b21c",
  "ssl_id": "a27be832f2e9441c8127fe48e3b5ac67",
  "ssl_name": "cert_demo",
  "status": 3,
  "url_domain": "www.example.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
