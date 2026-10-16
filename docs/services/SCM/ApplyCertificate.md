# ApplyCertificate

申请证书。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/apply`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书id。
  --agree_privacy_protection
    required    boolean    body    是否同意授权隐私协议。此处仅能设置为true才能成功申请证书。
    - true：同意隐私协议。
    - false：不同意隐私协议。
  --applicant_email
    required    string    body    申请人的邮箱。示例：example@huawei.com
  --applicant_name
    required    string    body    申请人的姓名。请输入中文、英文字符，下划线，中划线，英文逗号，英文句点，且长度为4到100字节。
  --applicant_phone
    required    string    body    申请人的电话号码。示例：13212345678
  --domain
    required    string    body    该证书绑定的域名。
    - 当购买的证书为“单域名”或“泛域名”类型的证书时，请直接填写单域名或泛域名即可。
    - 当购买的证书为“多域名”类型的证书时，需要选择1个域名作为主域名。
    示例：www.example.com
  --domain_method
    required    string    body    域名验证方式。
    - DNS：DNS验证，指在域名管理平台通过解析指定的DNS记录，验证域名所有权。
    - FILE：文件验证，指通过在服务器上创建指定文件的方式来验证域名所有权。
    - EMAIL：邮箱验证，指登录域名管理员邮箱，接收域名确认邮件并根据提示进行操作来验证域名所有权。
    DV域名型和DV基础版证书（GeoTrust入门级SSL证书和DigiCert免费SSL证书）默认通过“DNS验证”方式进行验证。
    纯IP（公网IP）的证书仅支持通过“文件验证”方式进行验证，且仅纯IP证书支持“文件验证”方式验证。
  --auto_dns_auth
    optional    boolean    body    是否将DNS验证信息推送到华为云解析服务。
    - true：推送。
    - false：不推送。
  --ca_hash_algorithm
    optional    string    body    签名算法。Geo OV证书必填。
    - DEFAULT
    - SHA-256
  --company_city
    optional    string    body    公司所在市区，OV和EV型证书必填。字符长度为0~63位。
  --company_name
    optional    string    body    公司名称，OV和EV型证书必填。字符长度为0~63位。
  --company_province
    optional    string    body    公司所在省份，OV和EV型证书必填。字符长度为0~63位。
  --company_unit
    optional    string    body    部门名称。字符长度为0~63位。
  --contact_email
    optional    string    body    技术联系人的邮箱。示例：example@huawei.com
  --contact_name
    optional    string    body    技术联系人的姓名。字符长度为0~63位。
  --contact_phone
    optional    string    body    技术联系人的电话号码。示例：13212345678
  --country
    optional    string    body    OV和EV型证书必填,国家编码，需符合正则"**[A-Za-z]{2}**"。
  --csr
    optional    string    body    证书CSR串，与域名必须匹配。
  --key_algorithm
    optional    string    body    密钥算法。默认RSA_2048
  --sans
    optional    string    body    绑定多域名类型证书的附加域名。
    当购买的证书为“多域名”类型的证书，且有可增加附加域名的额度时，才需要设置该值。
    多个域名需要以“;”隔开。
    示例：www.example.com;www.example1.com;www.example2.com
```

## 请求示例

1. 执行 `hcloud SCM ApplyCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ApplyCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agree_privacy_protection": true,
    "applicant_email": "value",
    "applicant_name": "value",
    "applicant_phone": "value",
    "auto_dns_auth": true,
    "ca_hash_algorithm": "value",
    "company_city": "value",
    "company_name": "value",
    "company_province": "value",
    "company_unit": "value",
    "contact_email": "value",
    "contact_name": "value",
    "contact_phone": "value",
    "country": "value",
    "csr": "value",
    "domain": "value",
    "domain_method": "value",
    "key_algorithm": "value",
    "sans": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud SCM ApplyCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_info
    string    请求结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_info": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
