# CreateCertificate

申请证书。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --distinguished_name.common_name
    required    string    body    证书通用名称（CN），名称只能由"-"、"_"、" "、"."、","、"*"、字母、数字、汉字组成，长度不能超过64位字符。
  --issuer_id
    required    string    body    父CA证书ID。
  --validity.type
    required    string    body    有效期类型，为必填值：
      - **YEAR** : 年（12个月）
      - **MONTH** : 月（统一按31天）
      - **DAY** : 日
      - **HOUR** : 小时
  --validity.value
    required    integer    body    证书有效期值，与type对应的类型值，换算成年需满足以下规则：
      - 根CA，有效期小于等于30年；
      - 从属CA与私有证书，有效期小于等于20年。
  --customized_extension.object_identifier
    optional    string    body    对象标识符。
    > 本参数需要满足ASN1规范的点分十进制符号格式的字符串，如1.3.6.1.4.1.2011.4.99。
  --customized_extension.value
    optional    string    body    自定义属性内容。
  --distinguished_name.country
    optional    string    body    国家编码，只能由英文组成，长度为2位字符。若不传入，则默认继承父CA对应的值。
  --distinguished_name.locality
    optional    string    body    地区名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。若不传入，则默认继承父CA对应的值。
  --distinguished_name.organization
    optional    string    body    组织名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。若不传入，则默认继承父CA对应的值。
  --distinguished_name.organizational_unit
    optional    string    body    组织单元名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。若不传入，则默认继承父CA对应的值。
  --distinguished_name.state
    optional    string    body    省市名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。若不传入，则默认继承父CA对应的值。
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件.
      取值为“all”
      取值为“0”
      满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --extended_key_usage.client_auth
    optional    boolean    body    客户端身份验证，OID为：1.3.6.1.5.5.7.3.2。
    - **true**
    - **false**
    > 客户端证书请启用本增强型密钥用法，默认为false。
  --extended_key_usage.code_signing
    optional    boolean    body    代码签名，OID为：1.3.6.1.5.5.7.3.3。
    - **true**
    - **false**
    > 签署可下载的可执行代码客户端认证，默认为false。
  --extended_key_usage.email_protection
    optional    boolean    body    安全电子邮件，OID为：1.3.6.1.5.5.7.3.4。
    - **true**
    - **false**
    > 电子邮件保护，默认为false。
  --extended_key_usage.server_auth
    optional    boolean    body    服务器身份验证，OID为：1.3.6.1.5.5.7.3.1。
    - **true**
    - **false**
    > 服务器证书请启用本增强型密钥用法，默认为false。
  --extended_key_usage.smart_card_logon
    optional    boolean    body    智能卡登录，OID为：1.3.6.1.4.1.311.20.2.2。
    - **true**
    - **false**
    > Active Directory登录，默认为false。
  --extended_key_usage.time_stamping
    optional    boolean    body    时间戳，OID为：1.3.6.1.5.5.7.3.8。
    - **true**
    - **false**
    > 将一个对象的哈希绑定到一个时间，默认为false。
  --key_algorithm
    optional    string    body    密钥算法，可选值如下：
      - **RSA2048** : RSA算法，密钥长度2048位；
      - **RSA4096** : RSA算法，密钥长度4096位；
      - **EC256** : 椭圆曲线算法（Elliptic Curve Digital Signature Algorithm (ECDSA)），密钥长度256位；
      - **EC384** : 椭圆曲线算法（Elliptic Curve Digital Signature Algorithm (ECDSA)），密钥长度384位；
      - **SM2** : 国家密码管理局颁发的椭圆曲线算法（签名哈希算法SM3），密钥长度256位。（中国站）
  --key_usages.[N]
    optional    array<string>    body    密钥用法，具体标准参见RFC 5280中:[4.2.1.3节](https://datatracker.ietf.org/doc/html/rfc5280#section-4.2.1.3)。
      - **digitalSignature** : 数字签名；
      - **nonRepudiation** : 不可抵赖；
      - **keyEncipherment** : 密钥用于加密密钥数据；
      - **dataEncipherment** : 用于加密数据；
      - **keyAgreement** : 密钥协商；
      - **keyCertSign** : 签发证书；
      - **cRLSign** : 签发吊销列表；
      - **encipherOnly** : 仅用于加密；
      - **decipherOnly** : 仅用于解密。
  --signature_algorithm
    optional    string    body    签名哈希算法，可选值如下：
      - **SHA256**
      - **SHA384**
      - **SHA512**
      - **SM3**（中国站）
  --subject_alternative_names.[N].type
    optional    string    body    备用名称类型，当前仅支持DNS、IP、EMAIL、URI。
    - **DNS**
    - **IP**
    - **EMAIL**
    - **URI**
  --subject_alternative_names.[N].value
    optional    string    body    对应备用名称类型的值。
      - DNS类型，长度为不超过253；
      - IP类型，长度不超过39，支持IPV4、IPV6；
      - EMAIL类型，长度不超过256；
      - URI类型，长度不超过253。
  --validity.start_from
    optional    integer    body    起始时间，为可选值:
      - 格式为时间戳（毫秒级），如1645146939688代表2022-02-18 09:15:39；
      - 不早于当前时间5分钟，即start_from > (current_time - 5min)。
```

## 请求示例

1. 执行 `hcloud CCM CreateCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM CreateCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "customized_extension": {
      "object_identifier": "value",
      "value": "value"
    },
    "distinguished_name": {
      "common_name": "value",
      "country": "value",
      "locality": "value",
      "organization": "value",
      "organizational_unit": "value",
      "state": "value"
    },
    "enterprise_project_id": "value",
    "extended_key_usage": {
      "client_auth": true,
      "code_signing": true,
      "email_protection": true,
      "server_auth": true,
      "smart_card_logon": true,
      "time_stamping": true
    },
    "issuer_id": "value",
    "key_algorithm": "value",
    "key_usages": [
      {}
    ],
    "signature_algorithm": "value",
    "subject_alternative_names": [
      {
        "type": "value",
        "value": "value"
      }
    ],
    "validity": {
      "start_from": 1,
      "type": "value",
      "value": 1
    }
  }
}
```

```bash
hcloud CCM CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    当前签发的证书ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "ae9a326a-b61e-4446-854d-cda30ffe31f5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
