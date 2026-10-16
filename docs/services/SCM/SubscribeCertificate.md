# SubscribeCertificate

购买SSL证书。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/buy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agree_privacy_protection
    required    boolean    body    是否同意隐私协议，此处仅能设置为true才能成功购买证书。
    - true：同意隐私协议。
    - false：不同意隐私协议。
  --cert_brand
    required    string    body    证书品牌，取值如下：
    - GEOTRUST(购买RapidSSL请传该值)
    - GLOBALSIGN
    - SYMANTEC
    - CFCA
    - TRUSTASIA
    - VTRUS
  --cert_type
    required    string    body    证书类型，取值如下：
    - DV_SSL_CERT
    - DV_SSL_CERT_BASIC
    - EV_SSL_CERT
    - EV_SSL_CERT_PRO
    - OV_SSL_CERT
    - OV_SSL_CERT_PRO
  --domain_numbers
    required    integer    body    域名数量。
    - 当“domain_type”选择的是“SINGLE_DOMAIN”或“WILDCARD”类型的证书时，域名数量取值为“1”。
    - 当“domain_type”选择的是“MULTI_DOMAIN”类型的证书时，域名数量取值范围为“2~100”。
  --domain_type
    required    string    body    域名类型，取值如下：
    - SINGLE_DOMAIN：单域名类型。
    - MULTI_DOMAIN：多域名类型。
    - WILDCARD：泛域名类型。
  --effective_time
    required    integer    body    证书有效期（年）。
  --order_number
    required    integer    body    购买的证书数量。取值范围为1~100。
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件。
    - 取值为“all”
    - 取值为“0”
    - 满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --is_auto_pay
    optional    boolean    body    是否开启自动支付。
    - true：开启自动支付。
    - false：不开启自动支付。
  --order_id
    optional    string    body    订单号。仅组合购买场景使用。
  --primary_domain_type
    optional    string    body    多域名中的主域名类型。
    - SINGLE_DOMAIN：主单域名
    - WILDCARD_DOMAIN：主泛域名
  --single_domain_number
    optional    integer    body    附加单域名数量。
  --tags.[N].key
    optional    string    body    标签键。
  --tags.[N].value
    optional    string    body    标签值。
  --wildcard_domain_number
    optional    integer    body    附加泛域名数量。
```

## 请求示例

1. 执行 `hcloud SCM SubscribeCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM SubscribeCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agree_privacy_protection": true,
    "cert_brand": "value",
    "cert_type": "value",
    "domain_numbers": 1,
    "domain_type": "value",
    "effective_time": 1,
    "enterprise_project_id": "value",
    "is_auto_pay": true,
    "order_id": "value",
    "order_number": 1,
    "primary_domain_type": "value",
    "single_domain_number": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "wildcard_domain_number": 1
  }
}
```

```bash
hcloud SCM SubscribeCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号。
  cert.[N].cert_id
    string    证书ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cert": [
    {
      "cert_id": "scs1481110651012"
    }
  ],
  "order_id": "CS1803192259ROA8U"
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
