# CreateCsr

创建CSR。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/csr`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    body    CSR绑定的域名。如果您想在提交证书申请时使用该CSR，必须确保证书绑定域名包含此处设置的域名。
  --name
    required    string    body    自定义CSR名称。
  --private_key_algo
    required    string    body    私钥算法。取值如下：
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
  --usage
    required    string    body    CSR用途。取值如下：
    - PERSONAL：个人证书
    - ENTERPRISE：企业证书
  --company_city
    optional    string    body    城市。当“usage”取值为“ENTERPRISE”时，本参数必填。取值示例：北京市。
  --company_country
    optional    string    body    国家，当“usage”取值为“ENTERPRISE”时，本参数必填。取值示例：CN。
  --company_name
    optional    string    body    公司名称。当“usage”取值为“ENTERPRISE”时，本参数必填。
  --company_province
    optional    string    body    省份，当“usage”取值为“ENTERPRISE”时，本参数必填。取值示例：北京市。
  --sans
    optional    string    body    CSR绑定的附加域名。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SCM CreateCsr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM CreateCsr --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "company_city": "string",
    "company_country": "string",
    "company_name": "string",
    "company_province": "string",
    "domain_name": "string",
    "name": "string",
    "private_key_algo": "string",
    "sans": "string",
    "usage": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SCM CreateCsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    CSR的ID。
  name
    string    自定义CSR名称。
  domain_name
    string    域名。
  sans
    string    CSR绑定的附加域名。
  private_key_algo
    string    密钥算法的类型。取值如下
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
  usage
    string    CSR用途。取值如下：
    - PERSONAL：个人证书
    - ENTERPRISE：企业证书
  company_country
    string    国家，当“usage”取值为“ENTERPRISE”时，本参数必填。
  company_province
    string    省份，当“usage”取值为“ENTERPRISE”时，本参数必填。
  company_city
    string    城市，当“usage”取值为“ENTERPRISE”时，本参数必填。
  company_name
    string    公司名称，当“usage”取值为“ENTERPRISE”时，本参数必填。
  create_time
    integer    CSR创建时间。
  update_time
    integer    CSR更新时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "company_city": "北京市",
  "company_country": "CN",
  "company_name": "company",
  "company_province": "北京市",
  "create_time": 1735804566545,
  "domain_name": "xxx.com",
  "id": "48e392628b0f47769e47d91acc7654a5",
  "name": "xxxx",
  "private_key_algo": "RSA_2048",
  "sans": "",
  "update_time": 1735804566545,
  "usage": "ENTERPRISE"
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
