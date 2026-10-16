# ShowCertificate

查询某张证书的详细信息。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`GET /v3/scm/certificates/{{certificate_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书id。
```

## 请求示例

```bash
hcloud SCM ShowCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书id。
  status
    string    证书状态。取值如下：
    - PAID：证书已支付，待申请证书。
    - ISSUED：证书已签发。
    - CHECKING：证书申请审核中。
    - CANCELCHECKING：取消证书申请审核中。
    - UNPASSED：证书申请未通过。
    - EXPIRED：证书已过期。
    - REVOKING：证书吊销申请审核中。
    - REVOKED：证书已吊销。
    - UPLOAD：证书托管中。
    - SUPPLEMENTCHECKING：多域名证书新增附加域名审核中。
    - CANCELSUPPLEMENTING：取消新增附加域名审核中。
  order_id
    string    订单id。
  name
    string    证书名称。
  type
    string    证书类型。取值如下：
    DV_SSL_CERT、DV_SSL_CERT_BASIC、EV_SSL_CERT、
    EV_SSL_CERT_PRO、OV_SSL_CERT、OV_SSL_CERT_PRO。
  brand
    string    证书品牌。取值如下：
    GLOBALSIGN、SYMANTEC、GEOTRUST、CFCA。
  push_support
    string    证书是否支持推送。
  revoke_reason
    string    证书吊销原因。
  signature_algorithm
    string    签名算法。
  issue_time
    string    证书签发时间，没有获取到有效值时为空。
  not_before
    string    证书生效时间，没有获取到有效值时为空。
  not_after
    string    证书失效时间，没有获取到有效值时为空。
  validity_period
    integer    证书有效期，按月为单位。[云证书管理服务提供了一种购买多年有效期证书的解决方案，这种多年有效期证书生效方式为多张有效期为1年的SSL证书叠加生效，例如：有效期为“3年”的证书实际包含3张有效期为1年且规格相同的SSL证书，在第一张证书到期前30天，系统自动以第一张证书的信息申请第二张证书，在第二张证书到期前30天，系统自动以第一张证书的信息申请第三张证书。](tag:hws)
  validation_method
    string    域名认证方式，取值如下：DNS、FILE、EMAIL。
  domain_type
    string    域名类型，取值如下：
    - SINGLE_DOMAIN：单域名
    - WILDCARD：通配符
    - MULTI_DOMAIN：多域名
  multi_domain_type
    string    多域名类型，取值如下：
    - primary_single：主单域名
    - primary_wildcard：主泛域名
  domain
    string    证书绑定域名。
  sans
    string    证书绑定的附加域名信息。
  domain_count
    integer    证书可绑定域名个数。
  wildcard_count
    integer    证书可绑定附加域名个数。
  fingerprint
    string    证书的SHA-1指纹。
  shared
    boolean    是否是共享资源。
  application_info.country
    string    国家。
  application_info.company_name
    string    公司名称。
  application_info.company_province
    string    公司省份。
  application_info.company_city
    string    公司所在城市。
  application_info.applicant_name
    string    申请人名称。
  application_info.applicant_phone
    string    申请人电话。
  application_info.applicant_email
    string    申请人邮箱。
  application_info.contact_name
    string    技术联系人名称。
  application_info.contact_phone
    string    技术联系人电话。
  application_info.contact_email
    string    技术联系人邮箱。
  description
    string    证书的描述。
  enterprise_project_id
    string    企业项目ID，默认为“0”。
    对于开通企业项目的用户，表示资源处于默认企业项目下。
    对于未开通企业项目的用户，表示资源未处于企业项目下。
  authentification.[N].record_name
    string    域名校验值名字。
  authentification.[N].record_type
    string    域名校验值类型。
  authentification.[N].record_value
    string    域名校验值。
  authentification.[N].domain
    string    校验值对应的域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authentification": [
    {
      "domain": "hosting-*****.test.cn",
      "record_name": "_dnsauth.hosting-****.test.cn",
      "record_type": "TXT",
      "record_value": "201801040000001ytm4q************cd8p7eg9ktlwfsord"
    }
  ],
  "brand": "SYMANTEC",
  "domain": "hosting-******.test.cn",
  "domain_count": 1,
  "domain_type": "SINGLE_DOMAIN",
  "enterprise_project_id": "0",
  "fingerprint": "185d687de3f44f2249d0e0f084efccb56b7c2cbe",
  "id": "scs1590053258704",
  "issue_time": null,
  "multi_domain_type": null,
  "name": "scm-testing",
  "not_after": null,
  "not_before": null,
  "order_id": "CS20052117270N7V9",
  "push_support": "OFF",
  "revoke_reason": null,
  "sans": null,
  "signature_algorithm": null,
  "status": "CHECKING_DOMAIN",
  "type": "DV_SSL_CERT",
  "validation_method": "DNS",
  "validity_period": 12,
  "wildcard_count": 0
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
