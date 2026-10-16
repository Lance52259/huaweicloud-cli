# CreateCertificateByCsr

通过CSR签发证书。功能约束如下：
- 1、当前默认参数如下：
  - CA 默认参数：
      - **keyUsage**: digitalSignature, keyCertSign, cRLSign，优先采用CSR中的参数；
      - **SignatureHashAlgorithm**: SHA384；
      - **PathLength**：0 （可自定义）。
  - 私有证书：
      - **keyUsage**: digitalSignature keyAgreement，优先采用CSR中的参数；
      - **SignatureHashAlgorithm**: SHA384；
- 2、当传入的type为**INTERMEDIATE_CA**时，创建出的从属CA证书，有以下限制：
  - 不占用CA配额。在查询CA列表时，不会返回该证书；
  - 只支持通过以下两个接口获取其信息：
      - GET /v1/private-certificate-authorities/{ca_id} 获取证书详情
      - POST /v1/private-certificate-authorities/{ca_id}/export 导出证书
  - 本接口返回的**certificate_id**即代表从属CA的**ca_id**；
  - 无法用于签发证书，密钥在用户侧。
- 3、当type为**ENTITY_CERT**时，创建出的私有证书，有以下特点：
  - 占用私有证书配额。在查询私有证书列表时，会返回该证书；
  - 除了导出时不包含密钥信息（密钥在用户端），其余用法与其它私有证书一致。
> 注：需要使用“\r\n”或“\n”代替换行符，将CSR转换成一串字符，可参考示例请求。注：目前，证书的组织信息、公钥算法以及公钥内容等均来自CSR文件，暂不支持API传入。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificates/csr`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --csr
    required    string    body    证书签名请求。请使用“\r\n”或“\n”替代证书签名请求中的换行符，若通过console端请求此接口，则无需做符号转换。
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
  --enterprise_project_id
    optional    string    body    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件.
      取值为“all”
      取值为“0”
      满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --path_length
    optional    integer    body    路径长度，仅当签发从属CA时有效。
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
  --type
    optional    string    body    证书类型，用于区分从属CA与私有证书。
      - **ENTITY_CERT** : 签发私有证书，为缺省值；
      - **INTERMEDIATE_CA** : 签发从属CA。
  --validity.start_from
    optional    integer    body    起始时间，为可选值:
      - 格式为时间戳（毫秒级），如1645146939688代表2022-02-18 09:15:39；
      - 不早于当前时间5分钟，即start_from > (current_time - 5min)。
```

## 请求示例

1. 执行 `hcloud CCM CreateCertificateByCsr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM CreateCertificateByCsr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "csr": "value",
    "enterprise_project_id": "value",
    "issuer_id": "value",
    "path_length": 1,
    "subject_alternative_names": [
      {
        "type": "value",
        "value": "value"
      }
    ],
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
hcloud CCM CreateCertificateByCsr --cli-profile=profileName --cli-jsonInput=request.json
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
  "certificate_id": "e3e10fc6-5dff-4a70-9cb5-320d258a6215"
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
