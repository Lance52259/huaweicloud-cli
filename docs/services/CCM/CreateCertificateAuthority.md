# CreateCertificateAuthority

创建CA，分以下三种情况：
- 创建根CA，根据参数介绍中，填写必选值；
- 创建从属CA，并需要直接激活该证书，根据参数介绍中，填写必选值；
- 创建从属CA，不需要直接激活该证书，请求body中只需要缺少此三个参数之一即可：issuer_id、signature_algorithm、validity。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --distinguished_name.common_name
    required    string    body    证书通用名称（CN），名称只能由"-"、"_"、" "、"."、","、"*"、字母、数字、汉字组成，长度不能超过64位字符。
  --distinguished_name.country
    required    string    body    国家编码，只能由英文组成，长度为2位字符。
  --distinguished_name.locality
    required    string    body    地区名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  --distinguished_name.organization
    required    string    body    组织名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  --distinguished_name.organizational_unit
    required    string    body    组织单元名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  --distinguished_name.state
    required    string    body    省市名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  --key_algorithm
    required    string    body    密钥算法，可选值如下：
      - **RSA2048** : RSA算法，密钥长度2048位；
      - **RSA4096** : RSA算法，密钥长度4096位；
      - **EC256** : 椭圆曲线算法（Elliptic Curve Digital Signature Algorithm (ECDSA)），密钥长度256位；
      - **EC384** : 椭圆曲线算法（Elliptic Curve Digital Signature Algorithm (ECDSA)），密钥长度384位；
      - **SM2** : 国家密码管理局颁发的椭圆曲线算法（签名哈希算法SM3），密钥长度256位。（中国站）
  --type
    required    string    body    创建的CA类型。
    - **ROOT** : 根CA
    - **SUBORDINATE** : 从属CA
  --ca_id
    optional    string    body    CA证书ID。如果为空，则创建按需CA；如果不为空，则保存包周期CA信息。
  --crl_configuration.crl_name
    optional    string    body    吊销列表文件名称。
    > 若用户不指定，系统将默认采用当前证书的父CA ID。
  --crl_configuration.enabled
    optional    boolean    body    是否启用CRL发布功能。
    - **true**
    - **false**
  --crl_configuration.obs_bucket_name
    optional    string    body    OBS桶名称。
    > 当需要启用CRL发布功能：
    > - 此参数为必填项，且用户必须已创建委托授权，授予PCA服务对OBS的相关权限，具体参见本文档：**证书吊销处理>查看是否具有委托权限**、**证书吊销处理>创建委托**；
    > - 指定的OBS桶必须存在，否则将报错。
  --crl_configuration.valid_days
    optional    integer    body    CRL更新周期，单位为"天"。当启用CRL发布功能，为必填项。
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件.
      取值为“all”
      取值为“0”
      满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --hsm_cluster_info.hsm_ca_cert
    optional    string    body    pem格式证书base64之后的字符串
  --hsm_cluster_info.hsm_cluster_id
    optional    string    body    加密机集群标识符
  --hsm_cluster_info.hsm_project
    optional    string    body    项目信息
  --issuer_id
    optional    string    body    父CA证书ID，分以下三种情况：
      - 创建根CA，根CA为自签名证书，无父CA，将忽略该参数；
      - 创建从属CA，并需要直接激活该证书，为必填值；
      - 创建从属CA，不需要直接激活该证书，本参数值将被忽略，激活证书时需要再次传入。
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
    > 缺省值如下：
    > - 根CA证书：默认为**[digitalSignature,keyCertSign,cRLSign]**，忽略用户传入值；
    > - 从属CA证书：默认为**[digitalSignature,keyCertSign,cRLSign]**，支持用户自定义。
  --path_length
    optional    integer    body    CA证书路径长度，分以下三种情况：
      - 创建根CA，为便于后期对证书层级的扩展，根CA默认不对路径长度做限制，故将忽略该参数。证书层级规划可由从属CA做限制；
      - 创建从属CA，并需要直接激活该证书，用户可自定义。缺省值为0；
      - 创建从属CA，不需要直接激活该证书，本参数值将被忽略。激活证书时若要自定义，需要再次传入；
  --signature_algorithm
    optional    string    body    签名哈希算法。
    - 分以下三种情况：
      - 创建根CA，为必填值；
      - 创建从属CA，并需要直接激活该证书，为必填值；
      - 创建从属CA，不需要直接激活该证书，本参数值将被忽略，激活证书时需要再次传入。
    - 可选值如下：
      - **SHA256**
      - **SHA384**
      - **SHA512**
      - **SM3**（中国站，密钥算法SM2）
  --validity.start_from
    optional    integer    body    起始时间，为可选值:
      - 格式为时间戳（毫秒级），如1645146939688代表2022-02-18 09:15:39；
      - 不早于当前时间5分钟，即start_from > (current_time - 5min)。
  --validity.type
    optional    string    body    有效期类型，为必填值：
      - **YEAR** : 年（12个月）
      - **MONTH** : 月（统一按31天）
      - **DAY** : 日
      - **HOUR** : 小时
  --validity.value
    optional    integer    body    证书有效期值，与type对应的类型值，换算成年需满足以下规则：
      - 根CA，有效期小于等于30年；
      - 从属CA与私有证书，有效期小于等于20年。
```

## 请求示例

1. 执行 `hcloud CCM CreateCertificateAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM CreateCertificateAuthority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ca_id": "value",
    "crl_configuration": {
      "crl_name": "value",
      "enabled": true,
      "obs_bucket_name": "value",
      "valid_days": 1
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
    "hsm_cluster_info": {
      "hsm_ca_cert": "value",
      "hsm_cluster_id": "value",
      "hsm_project": "value"
    },
    "issuer_id": "value",
    "key_algorithm": "value",
    "key_usages": [
      {}
    ],
    "path_length": 1,
    "signature_algorithm": "value",
    "type": "value",
    "validity": {
      "start_from": 1,
      "type": "value",
      "value": 1
    }
  }
}
```

```bash
hcloud CCM CreateCertificateAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ca_id
    string    当前签发的CA证书ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ca_id": "66504812-fedc-414a-9b7c-4c1836398524"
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
